package server

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/controller/api"
	"github.com/akimo12345/go-redfish-server/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// router builds the HTTP ServeMux with all Redfish API routes.
func router() *http.ServeMux {
	mux := http.NewServeMux()

	// --- Swagger UI ---
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	// --- Public routes (no auth) ---
	mux.HandleFunc("GET /redfish/v1", api.ServiceRoot)
	mux.HandleFunc("GET /redfish/v1/", api.ServiceRoot)
	mux.HandleFunc("POST /redfish/v1/SessionService/Sessions", api.CreateSession)

	// --- Protected: Systems ---
	mux.Handle("GET /redfish/v1/Systems", middleware.Auth(http.HandlerFunc(api.ListSystems)))
	mux.Handle("GET /redfish/v1/Systems/{systemId}", middleware.Auth(http.HandlerFunc(api.GetSystem)))
	mux.Handle("POST /redfish/v1/Systems/{systemId}/Actions/ComputerSystem.Reset", middleware.Auth(http.HandlerFunc(api.ResetSystem)))
	mux.Handle("GET /redfish/v1/Systems/{systemId}/ResetActionInfo", middleware.Auth(http.HandlerFunc(api.ResetActionInfo)))

	// --- Protected: Managers ---
	mux.Handle("GET /redfish/v1/Managers", middleware.Auth(http.HandlerFunc(api.ListManagers)))
	mux.Handle("GET /redfish/v1/Managers/{managerId}", middleware.Auth(http.HandlerFunc(api.GetManager)))

	// --- Protected: Chassis & Sensors ---
	mux.Handle("GET /redfish/v1/Chassis", middleware.Auth(http.HandlerFunc(api.ListChassis)))
	mux.Handle("GET /redfish/v1/Chassis/{chassisId}", middleware.Auth(http.HandlerFunc(api.GetChassis)))
	mux.Handle("GET /redfish/v1/Chassis/{chassisId}/Sensors", middleware.Auth(http.HandlerFunc(api.ListSensors)))
	mux.Handle("GET /redfish/v1/Chassis/{chassisId}/Sensors/{sensorId}", middleware.Auth(http.HandlerFunc(api.GetSensor)))

	// --- Protected: Account Service ---
	mux.Handle("GET /redfish/v1/AccountService", middleware.Auth(http.HandlerFunc(api.GetAccountService)))
	mux.Handle("GET /redfish/v1/AccountService/Accounts", middleware.Auth(http.HandlerFunc(api.ListAccounts)))
	mux.Handle("POST /redfish/v1/AccountService/Accounts", middleware.RequireRole("Administrator", http.HandlerFunc(api.CreateAccount)))
	mux.Handle("GET /redfish/v1/AccountService/Accounts/{accountId}", middleware.Auth(http.HandlerFunc(api.GetAccount)))
	mux.Handle("PATCH /redfish/v1/AccountService/Accounts/{accountId}", middleware.Auth(http.HandlerFunc(api.UpdateAccount)))
	mux.Handle("DELETE /redfish/v1/AccountService/Accounts/{accountId}", middleware.RequireRole("Administrator", http.HandlerFunc(api.DeleteAccount)))

	// --- Protected: Session Service ---
	mux.Handle("GET /redfish/v1/SessionService", middleware.Auth(http.HandlerFunc(api.GetSessionService)))
	mux.Handle("GET /redfish/v1/SessionService/Sessions", middleware.Auth(http.HandlerFunc(api.ListSessions)))
	mux.Handle("DELETE /redfish/v1/SessionService/Sessions/{sessionId}", middleware.Auth(http.HandlerFunc(api.DeleteSession)))

	// --- Protected: Event Service ---
	mux.Handle("GET /redfish/v1/EventService", middleware.Auth(http.HandlerFunc(api.GetEventService)))
	mux.Handle("GET /redfish/v1/EventService/SSE", middleware.Auth(http.HandlerFunc(api.SSEStream)))

	return mux
}
