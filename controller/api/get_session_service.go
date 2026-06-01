package api

import "net/http"

type sessionServiceOutput struct {
	ODataID        string `json:"@odata.id"`
	ODataType      string `json:"@odata.type"`
	ID             string `json:"Id"`
	Name           string `json:"Name"`
	ServiceEnabled bool   `json:"ServiceEnabled"`
	SessionTimeout int    `json:"SessionTimeout"`
	Sessions       Link   `json:"Sessions"`
}

// GetSessionService godoc
//
// @Summary		Get Session Service
// @Description	Returns the Session Service resource.
// @Tags			SessionService
// @Produce		json
// @Security		XAuthToken
// @Success		200	{object}	sessionServiceOutput
// @Failure		401	{object}	ErrorResponse
// @Router			/SessionService [get]
func GetSessionService(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, sessionServiceOutput{
		ODataID:        "/redfish/v1/SessionService",
		ODataType:      "#SessionService.v1_1_9.SessionService",
		ID:             "SessionService",
		Name:           "Session Service",
		ServiceEnabled: true,
		SessionTimeout: 3600,
		Sessions:       Link{ODataID: "/redfish/v1/SessionService/Sessions"},
	})
}
