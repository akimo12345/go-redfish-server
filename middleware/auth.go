package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/akimo12345/go-redfish-server/constants"
	"github.com/akimo12345/go-redfish-server/storages"
)

// Auth is the authentication middleware.
// It validates X-Auth-Token or Basic Auth, then sets session headers.
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Try token auth
		token := r.Header.Get(constants.HdrAuthToken)
		if token != "" {
			sess := storages.Exec().GetSessionByToken(token)
			if sess != nil {
				r.Header.Set(constants.HdrSessionUser, sess.UserName)
				r.Header.Set(constants.HdrSessionRole, sess.Roles[0])
				next.ServeHTTP(w, r)
				return
			}
		}

		// Try basic auth
		username, password, ok := r.BasicAuth()
		if ok {
			acc := storages.Exec().Authenticate(username, password)
			if acc != nil {
				r.Header.Set(constants.HdrSessionUser, acc.UserName)
				r.Header.Set(constants.HdrSessionRole, acc.RoleID)
				next.ServeHTTP(w, r)
				return
			}
		}

		// Unauthorized
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]string{
				"code":    "Base.1.0.GeneralError",
				"message": "Authentication required",
			},
		})
	})
}

// RequireRole wraps Auth and checks the user role against the required level.
func RequireRole(role string, next http.Handler) http.Handler {
	return Auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userRole := r.Header.Get(constants.HdrSessionRole)
		if !hasPermission(userRole, role) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]string{
					"code":    "Base.1.0.InsufficientPrivilege",
					"message": "Required role: " + role,
				},
			})
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func hasPermission(userRole, required string) bool {
	levels := map[string]int{
		constants.RoleAdministrator: 3,
		constants.RoleOperator:      2,
		constants.RoleReadOnly:      1,
	}
	return levels[userRole] >= levels[required]
}
