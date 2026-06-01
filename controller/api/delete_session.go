package api

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

// DeleteSession godoc
//
// @Summary		Delete Session (Logout)
// @Description	Delete a session to invalidate the token.
// @Tags			SessionService
// @Security		XAuthToken
// @Param			sessionId	path	string	true	"Session ID"
// @Success		204	"No Content"
// @Failure		401	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/SessionService/Sessions/{sessionId} [delete]
func DeleteSession(w http.ResponseWriter, r *http.Request) {
	if !storages.Exec().DeleteSession(r.PathValue("sessionId")) {
		writeError(w, http.StatusNotFound, "Session not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
