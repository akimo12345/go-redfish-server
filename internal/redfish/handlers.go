package redfish

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/akimo12345/go-redfish-server/internal/models"
	"github.com/akimo12345/go-redfish-server/internal/store"
)

// ============================================================
// Service Root
// ============================================================

// ServiceRoot handles GET /redfish/v1.
// This is the entry point for all Redfish API discovery.
func ServiceRoot(w http.ResponseWriter, r *http.Request) {
	root := models.ServiceRoot{
		ODataID:        "/redfish/v1",
		ODataType:      "#ServiceRoot.v1_15_0.ServiceRoot",
		ID:             "RootService",
		Name:           "Root Service",
		RedfishVersion: "1.17.0",
		UUID:           "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Systems:        models.Link{ODataID: "/redfish/v1/Systems"},
		Chassis:        models.Link{ODataID: "/redfish/v1/Chassis"},
		Managers:       models.Link{ODataID: "/redfish/v1/Managers"},
		AccountService: models.Link{ODataID: "/redfish/v1/AccountService"},
		SessionService: models.Link{ODataID: "/redfish/v1/SessionService"},
		EventService:   models.Link{ODataID: "/redfish/v1/EventService"},
	}
	writeJSON(w, http.StatusOK, root)
}

// ============================================================
// Systems (Compute Nodes)
// ============================================================

// SystemsCollection handles GET /redfish/v1/Systems.
// Returns the list of managed computer systems.
func SystemsCollection(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, models.Collection{
			ODataID:     "/redfish/v1/Systems",
			ODataType:   "#ComputerSystemCollection.ComputerSystemCollection",
			Name:        "Computer System Collection",
			Members:     []models.Link{{ODataID: "/redfish/v1/Systems/system"}},
			MemberCount: 1,
		})
	}
}

// GetSystem handles GET /redfish/v1/Systems/{systemId}.
// Returns the current system state including power status.
func GetSystem(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("systemId")
		if id != "system" {
			writeError(w, http.StatusNotFound, "System not found: "+id)
			return
		}

		powerState := st.GetPowerState()
		state := "Disabled"
		if powerState == "On" {
			state = "Enabled"
		}

		writeJSON(w, http.StatusOK, models.ComputerSystem{
			ODataID:    "/redfish/v1/Systems/system",
			ODataType:  "#ComputerSystem.v1_22_0.ComputerSystem",
			ID:         "system",
			Name:       "Managed System",
			PowerState: powerState,
			Status:     models.Status{State: state, Health: "OK"},
			Actions: models.SystemActions{
				Reset: models.ResetAction{
					Target:     "/redfish/v1/Systems/system/Actions/ComputerSystem.Reset",
					ActionInfo: "/redfish/v1/Systems/system/ResetActionInfo",
				},
			},
		})
	}
}

// ResetSystem handles POST /redfish/v1/Systems/{systemId}/Actions/ComputerSystem.Reset.
// Implements the power state machine with the following transitions:
//   - On: power on (fails if already on)
//   - ForceOff/GracefulShutdown: power off (fails if already off)
//   - ForceRestart/GracefulRestart/PowerCycle: off then on after 2s delay
func ResetSystem(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("systemId") != "system" {
			writeError(w, http.StatusNotFound, "System not found")
			return
		}

		var req models.ResetRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		current := st.GetPowerState()
		switch req.ResetType {
		case "On":
			if current == "On" {
				writeError(w, http.StatusConflict, "System is already On")
				return
			}
			st.SetPowerState("On")

		case "ForceOff", "GracefulShutdown":
			if current == "Off" {
				writeError(w, http.StatusConflict, "System is already Off")
				return
			}
			st.SetPowerState("Off")

		case "ForceRestart", "GracefulRestart", "PowerCycle":
			// Simulate reboot: off immediately, on after 2 seconds
			st.SetPowerState("Off")
			go func() {
				time.Sleep(2 * time.Second)
				st.SetPowerState("On")
			}()

		default:
			writeError(w, http.StatusBadRequest, "Invalid ResetType: "+req.ResetType+
				". Allowed: On, ForceOff, GracefulShutdown, ForceRestart, GracefulRestart, PowerCycle")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// ResetActionInfo handles GET /redfish/v1/Systems/{systemId}/ResetActionInfo.
// Returns metadata about the available reset types.
func ResetActionInfo(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"@odata.id":   "/redfish/v1/Systems/system/ResetActionInfo",
			"@odata.type": "#ActionInfo.v1_4_0.ActionInfo",
			"Id":          "ResetActionInfo",
			"Name":        "Reset Action Info",
			"Parameters": []map[string]interface{}{{
				"Name":            "ResetType",
				"Required":        true,
				"DataType":        "String",
				"AllowableValues": []string{"On", "ForceOff", "GracefulShutdown", "ForceRestart", "GracefulRestart", "PowerCycle"},
			}},
		})
	}
}

// ============================================================
// Managers (BMC)
// ============================================================

// ManagersCollection handles GET /redfish/v1/Managers.
func ManagersCollection(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, models.Collection{
			ODataID:     "/redfish/v1/Managers",
			ODataType:   "#ManagerCollection.ManagerCollection",
			Name:        "Manager Collection",
			Members:     []models.Link{{ODataID: "/redfish/v1/Managers/bmc"}},
			MemberCount: 1,
		})
	}
}

// GetManager handles GET /redfish/v1/Managers/{managerId}.
// Returns BMC information including firmware version and current time.
func GetManager(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("managerId") != "bmc" {
			writeError(w, http.StatusNotFound, "Manager not found")
			return
		}
		writeJSON(w, http.StatusOK, models.Manager{
			ODataID:         "/redfish/v1/Managers/bmc",
			ODataType:       "#Manager.v1_15_0.Manager",
			ID:              "bmc",
			Name:            "Go Redfish BMC",
			ManagerType:     "BMC",
			PowerState:      "On",
			Model:           "GoRedfishServer",
			FirmwareVersion: "1.0.0",
			DateTime:        time.Now().Format(time.RFC3339),
			Status:          models.Status{State: "Enabled", Health: "OK"},
		})
	}
}

// ============================================================
// Chassis & Sensors
// ============================================================

// ChassisCollection handles GET /redfish/v1/Chassis.
func ChassisCollection(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, models.Collection{
			ODataID:     "/redfish/v1/Chassis",
			ODataType:   "#ChassisCollection.ChassisCollection",
			Name:        "Chassis Collection",
			Members:     []models.Link{{ODataID: "/redfish/v1/Chassis/chassis"}},
			MemberCount: 1,
		})
	}
}

// GetChassis handles GET /redfish/v1/Chassis/{chassisId}.
func GetChassis(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("chassisId") != "chassis" {
			writeError(w, http.StatusNotFound, "Chassis not found")
			return
		}
		writeJSON(w, http.StatusOK, models.Chassis{
			ODataID:     "/redfish/v1/Chassis/chassis",
			ODataType:   "#Chassis.v1_25_0.Chassis",
			ID:          "chassis",
			Name:        "System Chassis",
			ChassisType: "RackMount",
			Status:      models.Status{State: "Enabled", Health: "OK"},
			Sensors:     models.Link{ODataID: "/redfish/v1/Chassis/chassis/Sensors"},
		})
	}
}

// SensorsCollection handles GET /redfish/v1/Chassis/{chassisId}/Sensors.
// Returns links to all available sensor resources.
func SensorsCollection(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sensors := st.GetAllSensors()
		members := make([]models.Link, 0, len(sensors))
		for _, s := range sensors {
			members = append(members, models.Link{ODataID: s.ODataID})
		}
		writeJSON(w, http.StatusOK, models.Collection{
			ODataID:     "/redfish/v1/Chassis/chassis/Sensors",
			ODataType:   "#SensorCollection.SensorCollection",
			Name:        "Sensor Collection",
			Members:     members,
			MemberCount: len(members),
		})
	}
}

// GetSensor handles GET /redfish/v1/Chassis/{chassisId}/Sensors/{sensorId}.
// Returns the current reading for a specific sensor.
func GetSensor(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sensor := st.GetSensor(r.PathValue("sensorId"))
		if sensor == nil {
			writeError(w, http.StatusNotFound, "Sensor not found")
			return
		}
		writeJSON(w, http.StatusOK, sensor)
	}
}

// ============================================================
// Account Service
// ============================================================

// GetAccountService handles GET /redfish/v1/AccountService.
func GetAccountService(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, models.AccountService{
			ODataID:           "/redfish/v1/AccountService",
			ODataType:         "#AccountService.v1_15_0.AccountService",
			ID:                "AccountService",
			Name:              "Account Service",
			MinPasswordLength: 8,
			MaxPasswordLength: 20,
			Accounts:          models.Link{ODataID: "/redfish/v1/AccountService/Accounts"},
		})
	}
}

// AccountsCollection handles GET /redfish/v1/AccountService/Accounts.
func AccountsCollection(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accounts := st.GetAllAccounts()
		members := make([]models.Link, 0, len(accounts))
		for _, acc := range accounts {
			members = append(members, models.Link{ODataID: acc.ODataID})
		}
		writeJSON(w, http.StatusOK, models.Collection{
			ODataID:     "/redfish/v1/AccountService/Accounts",
			ODataType:   "#ManagerAccountCollection.ManagerAccountCollection",
			Name:        "Accounts Collection",
			Members:     members,
			MemberCount: len(members),
		})
	}
}

// CreateAccount handles POST /redfish/v1/AccountService/Accounts.
// Requires Administrator role. Validates username, password length, and duplicate check.
func CreateAccount(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req models.CreateAccountRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if req.UserName == "" || req.Password == "" {
			writeError(w, http.StatusBadRequest, "UserName and Password are required")
			return
		}
		if len(req.Password) < 8 {
			writeError(w, http.StatusBadRequest, "Password must be at least 8 characters")
			return
		}
		if req.RoleID == "" {
			req.RoleID = "ReadOnly"
		}
		if st.GetAccount(req.UserName) != nil {
			writeError(w, http.StatusConflict, "Account already exists: "+req.UserName)
			return
		}

		acc := st.CreateAccount(req)
		w.Header().Set("Location", acc.ODataID)
		writeJSON(w, http.StatusCreated, acc)
	}
}

// GetAccount handles GET /redfish/v1/AccountService/Accounts/{accountId}.
func GetAccount(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc := st.GetAccount(r.PathValue("accountId"))
		if acc == nil {
			writeError(w, http.StatusNotFound, "Account not found")
			return
		}
		writeJSON(w, http.StatusOK, acc)
	}
}

// UpdateAccount handles PATCH /redfish/v1/AccountService/Accounts/{accountId}.
// Administrators can update any account. Non-admins can only update their own password.
func UpdateAccount(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		acc := st.GetAccount(r.PathValue("accountId"))
		if acc == nil {
			writeError(w, http.StatusNotFound, "Account not found")
			return
		}

		// Permission check: admin can edit anyone, others only themselves
		role := r.Header.Get("X-Session-Role")
		user := r.Header.Get("X-Session-User")
		if role != "Administrator" && user != acc.ID {
			writeError(w, http.StatusForbidden, "Cannot modify other users' accounts")
			return
		}

		var req models.UpdateAccountRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if req.Password != nil {
			acc.Password = *req.Password
		}
		if req.RoleID != nil && role == "Administrator" {
			acc.RoleID = *req.RoleID
		}
		if req.Enabled != nil && role == "Administrator" {
			acc.Enabled = *req.Enabled
		}

		writeJSON(w, http.StatusOK, acc)
	}
}

// DeleteAccount handles DELETE /redfish/v1/AccountService/Accounts/{accountId}.
// The default admin account cannot be deleted.
func DeleteAccount(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("accountId")
		if id == "admin" {
			writeError(w, http.StatusForbidden, "Cannot delete the default admin account")
			return
		}
		if !st.DeleteAccount(id) {
			writeError(w, http.StatusNotFound, "Account not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ============================================================
// Session Service
// ============================================================

// GetSessionService handles GET /redfish/v1/SessionService.
func GetSessionService(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, models.SessionService{
			ODataID:        "/redfish/v1/SessionService",
			ODataType:      "#SessionService.v1_1_9.SessionService",
			ID:             "SessionService",
			Name:           "Session Service",
			ServiceEnabled: true,
			SessionTimeout: 3600,
			Sessions:       models.Link{ODataID: "/redfish/v1/SessionService/Sessions"},
		})
	}
}

// SessionsCollection handles GET /redfish/v1/SessionService/Sessions.
func SessionsCollection(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessions := st.GetAllSessions()
		members := make([]models.Link, 0, len(sessions))
		for _, s := range sessions {
			members = append(members, models.Link{ODataID: s.ODataID})
		}
		writeJSON(w, http.StatusOK, models.Collection{
			ODataID:     "/redfish/v1/SessionService/Sessions",
			ODataType:   "#SessionCollection.SessionCollection",
			Name:        "Session Collection",
			Members:     members,
			MemberCount: len(members),
		})
	}
}

// DeleteSession handles DELETE /redfish/v1/SessionService/Sessions/{sessionId}.
// This effectively logs the user out.
func DeleteSession(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !st.DeleteSession(r.PathValue("sessionId")) {
			writeError(w, http.StatusNotFound, "Session not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ============================================================
// Event Service (Server-Sent Events)
// ============================================================

// GetEventService handles GET /redfish/v1/EventService.
func GetEventService(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, models.EventService{
			ODataID:            "/redfish/v1/EventService",
			ODataType:          "#EventService.v1_10_0.EventService",
			ID:                 "EventService",
			Name:               "Event Service",
			ServiceEnabled:     true,
			ServerSentEventURI: "/redfish/v1/EventService/SSE",
		})
	}
}

// SSEStream handles GET /redfish/v1/EventService/SSE.
// It opens a long-lived HTTP connection and streams events as they occur.
// Events are sent in standard SSE format: "data: {json}\n\n"
func SSEStream(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			writeError(w, http.StatusInternalServerError, "Streaming not supported")
			return
		}

		// Set SSE headers
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		flusher.Flush()

		// Subscribe to events
		ch := st.SubscribeEvents()
		defer st.UnsubscribeEvents(ch)

		// Stream until client disconnects
		for {
			select {
			case <-r.Context().Done():
				return
			case event := <-ch:
				data, _ := json.Marshal(event)
				fmt.Fprintf(w, "data: %s\n\n", data)
				flusher.Flush()
			}
		}
	}
}

// ============================================================
// Helper Functions
// ============================================================

// writeJSON serializes v to JSON and writes it to the response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError writes a Redfish-formatted error response.
func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.ErrorResponse{
		Error: models.RedfishError{
			Code:    "Base.1.0.GeneralError",
			Message: msg,
		},
	})
}
