package api

import (
	"encoding/json"
	"net/http"

	"github.com/akimo12345/go-redfish-server/constants"
	"github.com/akimo12345/go-redfish-server/storages"
)

type updateAccountInput struct {
	Password *string `json:"Password,omitempty" example:"NewP4ssw0rd"`
	RoleID   *string `json:"RoleId,omitempty" example:"Operator"`
	Enabled  *bool   `json:"Enabled,omitempty"`
}

// UpdateAccount godoc
//
// @Summary		Update Account
// @Description	Modify an existing user account (password, role, enabled).
// @Tags			AccountService
// @Accept			json
// @Produce		json
// @Security		XAuthToken
// @Param			accountId	path	string	true	"Account ID"
// @Param			body	body	updateAccountInput	true	"Fields to update"
// @Success		200	{object}	storages.Account
// @Failure		400	{object}	ErrorResponse
// @Failure		401	{object}	ErrorResponse
// @Failure		403	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/AccountService/Accounts/{accountId} [patch]
func UpdateAccount(w http.ResponseWriter, r *http.Request) {
	acc := storages.Exec().GetAccount(r.PathValue("accountId"))
	if acc == nil {
		writeError(w, http.StatusNotFound, "Account not found")
		return
	}

	role := r.Header.Get(constants.HdrSessionRole)
	user := r.Header.Get(constants.HdrSessionUser)
	if role != constants.RoleAdministrator && user != acc.ID {
		writeError(w, http.StatusForbidden, "Cannot modify other users accounts")
		return
	}

	var input updateAccountInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if input.Password != nil {
		acc.Password = *input.Password
	}
	if input.RoleID != nil && role == constants.RoleAdministrator {
		acc.RoleID = *input.RoleID
	}
	if input.Enabled != nil && role == constants.RoleAdministrator {
		acc.Enabled = *input.Enabled
	}

	writeJSON(w, http.StatusOK, acc)
}
