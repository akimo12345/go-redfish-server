package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/akimo12345/go-redfish-server/constants"
	"github.com/akimo12345/go-redfish-server/storages"
)

type createSessionInput struct {
	UserName string `json:"UserName" example:"admin"`
	Password string `json:"Password" example:"Passw0rd!"`
}

// CreateSession godoc
//
// @Summary		Create Session (Login)
// @Description	Authenticate and obtain an X-Auth-Token for subsequent API calls.
// @Tags			SessionService
// @Accept			json
// @Produce		json
// @Param			body	body	createSessionInput	true	"Credentials"
// @Success		201	{object}	storages.Session
// @Header			201	{string}	X-Auth-Token	"Session token"
// @Header			201	{string}	Location		"Session URI"
// @Failure		400	{object}	ErrorResponse
// @Failure		401	{object}	ErrorResponse
// @Router			/SessionService/Sessions [post]
func CreateSession(w http.ResponseWriter, r *http.Request) {
	var input createSessionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	input.UserName = strings.TrimSpace(input.UserName)
	acc := storages.Exec().Authenticate(input.UserName, input.Password)
	if acc == nil {
		writeError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	sess := storages.Exec().CreateSession(acc.UserName, acc.RoleID)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set(constants.HdrAuthToken, sess.Token)
	w.Header().Set("Location", sess.ODataID)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sess)
}
