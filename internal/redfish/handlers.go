package redfish

import (
"encoding/json"
"fmt"
"net/http"
"time"

"github.com/akimo12345/go-redfish-server/internal/models"
"github.com/akimo12345/go-redfish-server/internal/store"
)

func ServiceRoot(w http.ResponseWriter, r *http.Request) {
root := models.ServiceRoot{
ODataID: "/redfish/v1", ODataType: "#ServiceRoot.v1_15_0.ServiceRoot",
ID: "RootService", Name: "Root Service", RedfishVersion: "1.17.0",
UUID: "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
Systems: models.Link{ODataID: "/redfish/v1/Systems"},
Chassis: models.Link{ODataID: "/redfish/v1/Chassis"},
Managers: models.Link{ODataID: "/redfish/v1/Managers"},
AccountService: models.Link{ODataID: "/redfish/v1/AccountService"},
SessionService: models.Link{ODataID: "/redfish/v1/SessionService"},
EventService: models.Link{ODataID: "/redfish/v1/EventService"},
}
writeJSON(w, http.StatusOK, root)
}

func SystemsCollection(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
writeJSON(w, http.StatusOK, models.Collection{
ODataID: "/redfish/v1/Systems", ODataType: "#ComputerSystemCollection.ComputerSystemCollection",
Name: "Computer System Collection", Members: []models.Link{{ODataID: "/redfish/v1/Systems/system"}}, MemberCount: 1,
})
}
}

func GetSystem(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
id := r.PathValue("systemId")
if id != "system" { writeError(w, http.StatusNotFound, "Not found"); return }
ps := st.GetPowerState()
state := "Disabled"
if ps == "On" { state = "Enabled" }
writeJSON(w, http.StatusOK, models.ComputerSystem{
ODataID: "/redfish/v1/Systems/system", ODataType: "#ComputerSystem.v1_22_0.ComputerSystem",
ID: "system", Name: "Managed System", PowerState: ps,
Status: models.Status{State: state, Health: "OK"},
Actions: models.SystemActions{Reset: models.ResetAction{
Target: "/redfish/v1/Systems/system/Actions/ComputerSystem.Reset",
ActionInfo: "/redfish/v1/Systems/system/ResetActionInfo",
}},
})
}
}

func ResetSystem(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
if r.PathValue("systemId") != "system" { writeError(w, http.StatusNotFound, "Not found"); return }
var req models.ResetRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil { writeError(w, http.StatusBadRequest, "Invalid body"); return }
cur := st.GetPowerState()
switch req.ResetType {
case "On":
if cur == "On" { writeError(w, http.StatusConflict, "Already On"); return }
st.SetPowerState("On")
case "ForceOff", "GracefulShutdown":
if cur == "Off" { writeError(w, http.StatusConflict, "Already Off"); return }
st.SetPowerState("Off")
case "ForceRestart", "GracefulRestart", "PowerCycle":
st.SetPowerState("Off")
go func() { time.Sleep(2 * time.Second); st.SetPowerState("On") }()
default:
writeError(w, http.StatusBadRequest, "Invalid ResetType: "+req.ResetType); return
}
w.WriteHeader(http.StatusNoContent)
}
}

func ResetActionInfo(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
writeJSON(w, http.StatusOK, map[string]interface{}{
"@odata.id": "/redfish/v1/Systems/system/ResetActionInfo", "@odata.type": "#ActionInfo.v1_4_0.ActionInfo",
"Id": "ResetActionInfo", "Name": "Reset Action Info",
"Parameters": []map[string]interface{}{{"Name": "ResetType", "Required": true, "DataType": "String",
"AllowableValues": []string{"On", "ForceOff", "GracefulShutdown", "ForceRestart", "GracefulRestart", "PowerCycle"}}},
})
}
}

func ManagersCollection(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
writeJSON(w, http.StatusOK, models.Collection{
ODataID: "/redfish/v1/Managers", ODataType: "#ManagerCollection.ManagerCollection",
Name: "Manager Collection", Members: []models.Link{{ODataID: "/redfish/v1/Managers/bmc"}}, MemberCount: 1,
})
}
}

func GetManager(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
if r.PathValue("managerId") != "bmc" { writeError(w, http.StatusNotFound, "Not found"); return }
writeJSON(w, http.StatusOK, models.Manager{
ODataID: "/redfish/v1/Managers/bmc", ODataType: "#Manager.v1_15_0.Manager",
ID: "bmc", Name: "Go Redfish BMC", ManagerType: "BMC", PowerState: "On",
Model: "GoRedfishServer", FirmwareVersion: "1.0.0", DateTime: time.Now().Format(time.RFC3339),
Status: models.Status{State: "Enabled", Health: "OK"},
})
}
}

func ChassisCollection(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
writeJSON(w, http.StatusOK, models.Collection{
ODataID: "/redfish/v1/Chassis", ODataType: "#ChassisCollection.ChassisCollection",
Name: "Chassis Collection", Members: []models.Link{{ODataID: "/redfish/v1/Chassis/chassis"}}, MemberCount: 1,
})
}
}

func GetChassis(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
if r.PathValue("chassisId") != "chassis" { writeError(w, http.StatusNotFound, "Not found"); return }
writeJSON(w, http.StatusOK, models.Chassis{
ODataID: "/redfish/v1/Chassis/chassis", ODataType: "#Chassis.v1_25_0.Chassis",
ID: "chassis", Name: "System Chassis", ChassisType: "RackMount",
Status: models.Status{State: "Enabled", Health: "OK"},
Sensors: models.Link{ODataID: "/redfish/v1/Chassis/chassis/Sensors"},
})
}
}

func SensorsCollection(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
sensors := st.GetAllSensors()
members := make([]models.Link, 0, len(sensors))
for _, s := range sensors { members = append(members, models.Link{ODataID: s.ODataID}) }
writeJSON(w, http.StatusOK, models.Collection{
ODataID: "/redfish/v1/Chassis/chassis/Sensors", ODataType: "#SensorCollection.SensorCollection",
Name: "Sensor Collection", Members: members, MemberCount: len(members),
})
}
}

func GetSensor(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
sensor := st.GetSensor(r.PathValue("sensorId"))
if sensor == nil { writeError(w, http.StatusNotFound, "Sensor not found"); return }
writeJSON(w, http.StatusOK, sensor)
}
}

func GetAccountService(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
writeJSON(w, http.StatusOK, models.AccountService{
ODataID: "/redfish/v1/AccountService", ODataType: "#AccountService.v1_15_0.AccountService",
ID: "AccountService", Name: "Account Service", MinPasswordLength: 8, MaxPasswordLength: 20,
Accounts: models.Link{ODataID: "/redfish/v1/AccountService/Accounts"},
})
}
}

func AccountsCollection(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
accounts := st.GetAllAccounts()
members := make([]models.Link, 0, len(accounts))
for _, acc := range accounts { members = append(members, models.Link{ODataID: acc.ODataID}) }
writeJSON(w, http.StatusOK, models.Collection{
ODataID: "/redfish/v1/AccountService/Accounts", ODataType: "#ManagerAccountCollection.ManagerAccountCollection",
Name: "Accounts Collection", Members: members, MemberCount: len(members),
})
}
}

func CreateAccount(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
var req models.CreateAccountRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil { writeError(w, http.StatusBadRequest, "Invalid body"); return }
if req.UserName == "" || req.Password == "" { writeError(w, http.StatusBadRequest, "UserName and Password required"); return }
if len(req.Password) < 8 { writeError(w, http.StatusBadRequest, "Password min 8 chars"); return }
if req.RoleID == "" { req.RoleID = "ReadOnly" }
if st.GetAccount(req.UserName) != nil { writeError(w, http.StatusConflict, "Account exists"); return }
acc := st.CreateAccount(req)
w.Header().Set("Location", acc.ODataID)
writeJSON(w, http.StatusCreated, acc)
}
}

func GetAccount(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
acc := st.GetAccount(r.PathValue("accountId"))
if acc == nil { writeError(w, http.StatusNotFound, "Not found"); return }
writeJSON(w, http.StatusOK, acc)
}
}

func UpdateAccount(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
acc := st.GetAccount(r.PathValue("accountId"))
if acc == nil { writeError(w, http.StatusNotFound, "Not found"); return }
role := r.Header.Get("X-Session-Role")
user := r.Header.Get("X-Session-User")
if role != "Administrator" && user != acc.ID { writeError(w, http.StatusForbidden, "Forbidden"); return }
var req models.UpdateAccountRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil { writeError(w, http.StatusBadRequest, "Invalid body"); return }
if req.Password != nil { acc.Password = *req.Password }
if req.RoleID != nil && role == "Administrator" { acc.RoleID = *req.RoleID }
if req.Enabled != nil && role == "Administrator" { acc.Enabled = *req.Enabled }
writeJSON(w, http.StatusOK, acc)
}
}

func DeleteAccount(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
id := r.PathValue("accountId")
if id == "admin" { writeError(w, http.StatusForbidden, "Cannot delete admin"); return }
if !st.DeleteAccount(id) { writeError(w, http.StatusNotFound, "Not found"); return }
w.WriteHeader(http.StatusNoContent)
}
}

func GetSessionService(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
writeJSON(w, http.StatusOK, models.SessionService{
ODataID: "/redfish/v1/SessionService", ODataType: "#SessionService.v1_1_9.SessionService",
ID: "SessionService", Name: "Session Service", ServiceEnabled: true, SessionTimeout: 3600,
Sessions: models.Link{ODataID: "/redfish/v1/SessionService/Sessions"},
})
}
}

func SessionsCollection(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
sessions := st.GetAllSessions()
members := make([]models.Link, 0, len(sessions))
for _, s := range sessions { members = append(members, models.Link{ODataID: s.ODataID}) }
writeJSON(w, http.StatusOK, models.Collection{
ODataID: "/redfish/v1/SessionService/Sessions", ODataType: "#SessionCollection.SessionCollection",
Name: "Session Collection", Members: members, MemberCount: len(members),
})
}
}

func DeleteSession(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
if !st.DeleteSession(r.PathValue("sessionId")) { writeError(w, http.StatusNotFound, "Not found"); return }
w.WriteHeader(http.StatusNoContent)
}
}

func GetEventService(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
writeJSON(w, http.StatusOK, models.EventService{
ODataID: "/redfish/v1/EventService", ODataType: "#EventService.v1_10_0.EventService",
ID: "EventService", Name: "Event Service", ServiceEnabled: true,
ServerSentEventURI: "/redfish/v1/EventService/SSE",
})
}
}

func SSEStream(st *store.Store) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
flusher, ok := w.(http.Flusher)
if !ok { writeError(w, http.StatusInternalServerError, "Streaming not supported"); return }
w.Header().Set("Content-Type", "text/event-stream")
w.Header().Set("Cache-Control", "no-cache")
w.Header().Set("Connection", "keep-alive")
flusher.Flush()
ch := st.SubscribeEvents()
defer st.UnsubscribeEvents(ch)
for {
select {
case <-r.Context().Done(): return
case event := <-ch:
data, _ := json.Marshal(event)
fmt.Fprintf(w, "data: %s\n\n", data)
flusher.Flush()
}
}
}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(status)
json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(status)
json.NewEncoder(w).Encode(models.ErrorResponse{Error: models.RedfishError{Code: "Base.1.0.GeneralError", Message: msg}})
}
