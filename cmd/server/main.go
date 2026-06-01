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
if port == "" { port = "8443" }
st := store.New()
mux := http.NewServeMux()

mux.HandleFunc("GET /redfish/v1", redfish.ServiceRoot)
mux.HandleFunc("GET /redfish/v1/", redfish.ServiceRoot)
mux.HandleFunc("POST /redfish/v1/SessionService/Sessions", auth.CreateSession(st))

mux.Handle("GET /redfish/v1/Systems", auth.Middleware(st, http.HandlerFunc(redfish.SystemsCollection(st))))
mux.Handle("GET /redfish/v1/Systems/{systemId}", auth.Middleware(st, http.HandlerFunc(redfish.GetSystem(st))))
mux.Handle("POST /redfish/v1/Systems/{systemId}/Actions/ComputerSystem.Reset", auth.Middleware(st, http.HandlerFunc(redfish.ResetSystem(st))))
mux.Handle("GET /redfish/v1/Systems/{systemId}/ResetActionInfo", auth.Middleware(st, http.HandlerFunc(redfish.ResetActionInfo(st))))

mux.Handle("GET /redfish/v1/Managers", auth.Middleware(st, http.HandlerFunc(redfish.ManagersCollection(st))))
mux.Handle("GET /redfish/v1/Managers/{managerId}", auth.Middleware(st, http.HandlerFunc(redfish.GetManager(st))))

mux.Handle("GET /redfish/v1/Chassis", auth.Middleware(st, http.HandlerFunc(redfish.ChassisCollection(st))))
mux.Handle("GET /redfish/v1/Chassis/{chassisId}", auth.Middleware(st, http.HandlerFunc(redfish.GetChassis(st))))
mux.Handle("GET /redfish/v1/Chassis/{chassisId}/Sensors", auth.Middleware(st, http.HandlerFunc(redfish.SensorsCollection(st))))
mux.Handle("GET /redfish/v1/Chassis/{chassisId}/Sensors/{sensorId}", auth.Middleware(st, http.HandlerFunc(redfish.GetSensor(st))))

mux.Handle("GET /redfish/v1/AccountService", auth.Middleware(st, http.HandlerFunc(redfish.GetAccountService(st))))
mux.Handle("GET /redfish/v1/AccountService/Accounts", auth.Middleware(st, http.HandlerFunc(redfish.AccountsCollection(st))))
mux.Handle("POST /redfish/v1/AccountService/Accounts", auth.RequireRole(st, "Administrator", http.HandlerFunc(redfish.CreateAccount(st))))
mux.Handle("GET /redfish/v1/AccountService/Accounts/{accountId}", auth.Middleware(st, http.HandlerFunc(redfish.GetAccount(st))))
mux.Handle("PATCH /redfish/v1/AccountService/Accounts/{accountId}", auth.Middleware(st, http.HandlerFunc(redfish.UpdateAccount(st))))
mux.Handle("DELETE /redfish/v1/AccountService/Accounts/{accountId}", auth.RequireRole(st, "Administrator", http.HandlerFunc(redfish.DeleteAccount(st))))

mux.Handle("GET /redfish/v1/SessionService", auth.Middleware(st, http.HandlerFunc(redfish.GetSessionService(st))))
mux.Handle("GET /redfish/v1/SessionService/Sessions", auth.Middleware(st, http.HandlerFunc(redfish.SessionsCollection(st))))
mux.Handle("DELETE /redfish/v1/SessionService/Sessions/{sessionId}", auth.Middleware(st, http.HandlerFunc(redfish.DeleteSession(st))))

mux.Handle("GET /redfish/v1/EventService", auth.Middleware(st, http.HandlerFunc(redfish.GetEventService(st))))
mux.Handle("GET /redfish/v1/EventService/SSE", auth.Middleware(st, http.HandlerFunc(redfish.SSEStream(st))))

addr := fmt.Sprintf(":%s", port)
log.Printf("Go Redfish Mock Server starting on %s", addr)
log.Printf("  Service Root: http://localhost:%s/redfish/v1", port)
log.Printf("  Credentials: admin / Passw0rd!")
log.Fatal(http.ListenAndServe(addr, mux))
}
