// Package main is the entry point for the Go Redfish Mock Server.
// It initializes the in-memory store, registers all Redfish API routes,
// and starts the HTTP server.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/akimo12345/go-redfish-server/internal/auth"
	"github.com/akimo12345/go-redfish-server/internal/redfish"
	"github.com/akimo12345/go-redfish-server/internal/store"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8443"
	}

	// Initialize in-memory store with default state
	st := store.New()

	// Create HTTP router using Go 1.22 enhanced ServeMux
	mux := http.NewServeMux()

	// --- Public routes (no authentication required) ---
	mux.HandleFunc("GET /redfish/v1", redfish.ServiceRoot)
	mux.HandleFunc("GET /redfish/v1/", redfish.ServiceRoot)
	mux.HandleFunc("POST /redfish/v1/SessionService/Sessions", auth.CreateSession(st))

	// --- Protected: Systems ---
	mux.Handle("GET /redfish/v1/Systems", auth.Middleware(st, http.HandlerFunc(redfish.SystemsCollection(st))))
	mux.Handle("GET /redfish/v1/Systems/{systemId}", auth.Middleware(st, http.HandlerFunc(redfish.GetSystem(st))))
	mux.Handle("POST /redfish/v1/Systems/{systemId}/Actions/ComputerSystem.Reset", auth.Middleware(st, http.HandlerFunc(redfish.ResetSystem(st))))
	mux.Handle("GET /redfish/v1/Systems/{systemId}/ResetActionInfo", auth.Middleware(st, http.HandlerFunc(redfish.ResetActionInfo(st))))

	// --- Protected: Managers ---
	mux.Handle("GET /redfish/v1/Managers", auth.Middleware(st, http.HandlerFunc(redfish.ManagersCollection(st))))
	mux.Handle("GET /redfish/v1/Managers/{managerId}", auth.Middleware(st, http.HandlerFunc(redfish.GetManager(st))))

	// --- Protected: Chassis & Sensors ---
	mux.Handle("GET /redfish/v1/Chassis", auth.Middleware(st, http.HandlerFunc(redfish.ChassisCollection(st))))
	mux.Handle("GET /redfish/v1/Chassis/{chassisId}", auth.Middleware(st, http.HandlerFunc(redfish.GetChassis(st))))
	mux.Handle("GET /redfish/v1/Chassis/{chassisId}/Sensors", auth.Middleware(st, http.HandlerFunc(redfish.SensorsCollection(st))))
	mux.Handle("GET /redfish/v1/Chassis/{chassisId}/Sensors/{sensorId}", auth.Middleware(st, http.HandlerFunc(redfish.GetSensor(st))))

	// --- Protected: Account Service (CRUD, admin-only for create/delete) ---
	mux.Handle("GET /redfish/v1/AccountService", auth.Middleware(st, http.HandlerFunc(redfish.GetAccountService(st))))
	mux.Handle("GET /redfish/v1/AccountService/Accounts", auth.Middleware(st, http.HandlerFunc(redfish.AccountsCollection(st))))
	mux.Handle("POST /redfish/v1/AccountService/Accounts", auth.RequireRole(st, "Administrator", http.HandlerFunc(redfish.CreateAccount(st))))
	mux.Handle("GET /redfish/v1/AccountService/Accounts/{accountId}", auth.Middleware(st, http.HandlerFunc(redfish.GetAccount(st))))
	mux.Handle("PATCH /redfish/v1/AccountService/Accounts/{accountId}", auth.Middleware(st, http.HandlerFunc(redfish.UpdateAccount(st))))
	mux.Handle("DELETE /redfish/v1/AccountService/Accounts/{accountId}", auth.RequireRole(st, "Administrator", http.HandlerFunc(redfish.DeleteAccount(st))))

	// --- Protected: Session Service ---
	mux.Handle("GET /redfish/v1/SessionService", auth.Middleware(st, http.HandlerFunc(redfish.GetSessionService(st))))
	mux.Handle("GET /redfish/v1/SessionService/Sessions", auth.Middleware(st, http.HandlerFunc(redfish.SessionsCollection(st))))
	mux.Handle("DELETE /redfish/v1/SessionService/Sessions/{sessionId}", auth.Middleware(st, http.HandlerFunc(redfish.DeleteSession(st))))

	// --- Protected: Event Service (SSE) ---
	mux.Handle("GET /redfish/v1/EventService", auth.Middleware(st, http.HandlerFunc(redfish.GetEventService(st))))
	mux.Handle("GET /redfish/v1/EventService/SSE", auth.Middleware(st, http.HandlerFunc(redfish.SSEStream(st))))

	// Start server
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Go Redfish Mock Server starting on %s", addr)
	log.Printf("  Service Root: http://localhost:%s/redfish/v1", port)
	log.Printf("  Credentials:  admin / Passw0rd!")
	log.Fatal(http.ListenAndServe(addr, mux))
}
