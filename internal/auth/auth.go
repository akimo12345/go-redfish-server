package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/akimo12345/go-redfish-server/internal/models"
	"github.com/akimo12345/go-redfish-server/internal/store"
)

// Middleware authenticates requests via X-Auth-Token header or HTTP Basic Auth.
// On success, it sets X-Session-User and X-Session-Role headers for downstream handlers.
// On failure, it returns 401 Unauthorized with a Redfish error response.
func Middleware(st *store.Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Try token-based authentication first (X-Auth-Token header)
		token := r.Header.Get("X-Auth-Token")
		if token != "" {
			sess := st.GetSessionByToken(token)
			if sess != nil {
				r.Header.Set("X-Session-User", sess.UserName)
				r.Header.Set("X-Session-Role", sess.Roles[0])
				next.ServeHTTP(w, r)
				return
			}
		}

		// Fall back to HTTP Basic Authentication
		username, password, ok := r.BasicAuth()
		if ok {
			acc := st.Authenticate(username, password)
			if acc != nil {
				r.Header.Set("X-Session-User", acc.UserName)
				r.Header.Set("X-Session-Role", acc.RoleID)
				next.ServeHTTP(w, r)
				return
			}
		}

		// No valid credentials found
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(models.ErrorResponse{
			Error: models.RedfishError{
				Code:    "Base.1.0.GeneralError",
				Message: "Authentication required. Provide X-Auth-Token header or Basic Auth.",
			},
		})
	})
}

// RequireRole wraps Middleware and additionally checks that the authenticated
// user has sufficient privilege level. Role hierarchy: Administrator > Operator > ReadOnly.
func RequireRole(st *store.Store, role string, next http.Handler) http.Handler {
	return Middleware(st, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userRole := r.Header.Get("X-Session-Role")
		if !hasPermission(userRole, role) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(models.ErrorResponse{
				Error: models.RedfishError{
					Code:    "Base.1.0.InsufficientPrivilege",
					Message: "Required role: " + role,
				},
			})
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// hasPermission checks if userRole meets or exceeds the required permission level.
func hasPermission(userRole, required string) bool {
	levels := map[string]int{
		"Administrator": 3,
		"Operator":      2,
		"ReadOnly":      1,
	}
	return levels[userRole] >= levels[required]
}

// CreateSession handles POST /redfish/v1/SessionService/Sessions.
// It validates credentials and returns a new session with X-Auth-Token header.
func CreateSession(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			UserName string `json:"UserName"`
			Password string `json:"Password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(models.ErrorResponse{
				Error: models.RedfishError{Code: "Base.1.0.GeneralError", Message: "Invalid request body"},
			})
			return
		}

		req.UserName = strings.TrimSpace(req.UserName)
		acc := st.Authenticate(req.UserName, req.Password)
		if acc == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(models.ErrorResponse{
				Error: models.RedfishError{Code: "Base.1.0.GeneralError", Message: "Invalid credentials"},
			})
			return
		}

		sess := st.CreateSession(acc.UserName, acc.RoleID)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Auth-Token", sess.Token)
		w.Header().Set("Location", sess.ODataID)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(sess)
	}
}
