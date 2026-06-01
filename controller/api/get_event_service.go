package api

import "net/http"

type eventServiceOutput struct {
	ODataID            string `json:"@odata.id"`
	ODataType          string `json:"@odata.type"`
	ID                 string `json:"Id"`
	Name               string `json:"Name"`
	ServiceEnabled     bool   `json:"ServiceEnabled"`
	ServerSentEventURI string `json:"ServerSentEventUri"`
}

// GetEventService godoc
//
// @Summary		Get Event Service
// @Description	Returns the Event Service resource with SSE endpoint.
// @Tags			EventService
// @Produce		json
// @Security		XAuthToken
// @Success		200	{object}	eventServiceOutput
// @Failure		401	{object}	ErrorResponse
// @Router			/EventService [get]
func GetEventService(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, eventServiceOutput{
		ODataID:            "/redfish/v1/EventService",
		ODataType:          "#EventService.v1_10_0.EventService",
		ID:                 "EventService",
		Name:               "Event Service",
		ServiceEnabled:     true,
		ServerSentEventURI: "/redfish/v1/EventService/SSE",
	})
}
