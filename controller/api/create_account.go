package api

import (
	"encoding/json"
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

type createAccountInput struct {
	UserName string `json:"UserName" example:"newuser"`
	Password string `json:"Password" example:"MyPassw0rd"`
	RoleID   string `json:"RoleId" example:"Operator"`
}

// CreateAccount godoc
//
// @Summary		Create Account
// @Description	Create a new user account. Requires Administrator role.
// @Tags			AccountService
// @Accept			json
// @Produce		json
// @Security		XAuthToken
// @Param			body	body	createAccountInput	true	"Account info"
// @Success		201	{object}	storages.Account
// @Failure		400	{object}	ErrorResponse
// @Failure		401	{object}	ErrorResponse
// @Failure		403	{object}	ErrorResponse
// @Failure		409	{object}	ErrorResponse
// @Router			/AccountService/Accounts [post]
func CreateAccount(w http.ResponseWriter, r *http.Request) {
	var input createAccountInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if input.UserName == "" || input.Password == "" {
		writeError(w, http.StatusBadRequest, "UserName and Password are required")
		return
	}
	if len(input.Password) < 8 {
		writeError(w, http.StatusBadRequest, "Password must be at least 8 characters")
		return
	}
	if input.RoleID == "" {
		input.RoleID = "ReadOnly"
	}
	if storages.Exec().GetAccount(input.UserName) != nil {
		writeError(w, http.StatusConflict, "Account already exists: "+input.UserName)
		return
	}

	acc := storages.Exec().CreateAccount(input.UserName, input.Password, input.RoleID)
	w.Header().Set("Location", acc.ODataID)
	writeJSON(w, http.StatusCreated, acc)
}
