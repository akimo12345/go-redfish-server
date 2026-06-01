package api

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

// GetAccount godoc
//
// @Summary		Get Account
// @Description	Returns a specific user account.
// @Tags			AccountService
// @Produce		json
// @Security		XAuthToken
// @Param			accountId	path	string	true	"Account ID (username)"
// @Success		200	{object}	storages.Account
// @Failure		401	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/AccountService/Accounts/{accountId} [get]
func GetAccount(w http.ResponseWriter, r *http.Request) {
	acc := storages.Exec().GetAccount(r.PathValue("accountId"))
	if acc == nil {
		writeError(w, http.StatusNotFound, "Account not found")
		return
	}
	writeJSON(w, http.StatusOK, acc)
}
