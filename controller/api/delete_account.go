package api

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

// DeleteAccount godoc
//
// @Summary		Delete Account
// @Description	Delete a user account. Requires Administrator role.
// @Tags			AccountService
// @Security		XAuthToken
// @Param			accountId	path	string	true	"Account ID"
// @Success		204	"No Content"
// @Failure		401	{object}	ErrorResponse
// @Failure		403	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/AccountService/Accounts/{accountId} [delete]
func DeleteAccount(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("accountId")
	if id == "admin" {
		writeError(w, http.StatusForbidden, "Cannot delete the default admin account")
		return
	}
	if !storages.Exec().DeleteAccount(id) {
		writeError(w, http.StatusNotFound, "Account not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
