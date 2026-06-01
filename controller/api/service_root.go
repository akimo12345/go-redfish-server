package api

import "net/http"

type serviceRootOutput struct {
	ODataID        string `json:"@odata.id"`
	ODataType      string `json:"@odata.type"`
	ID             string `json:"Id"`
	Name           string `json:"Name"`
	RedfishVersion string `json:"RedfishVersion"`
	UUID           string `json:"UUID"`
	Systems        Link   `json:"Systems"`
	Chassis        Link   `json:"Chassis"`
	Managers       Link   `json:"Managers"`
	AccountService Link   `json:"AccountService"`
	SessionService Link   `json:"SessionService"`
	EventService   Link   `json:"EventService"`
}

// ServiceRoot godoc
//
// @Summary		Get Service Root
// @Description	Returns the Redfish Service Root, the entry point for all API discovery.
// @Tags			ServiceRoot
// @Produce		json
// @Success		200	{object}	serviceRootOutput
// @Router			/redfish/v1 [get]
func ServiceRoot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, serviceRootOutput{
		ODataID:        "/redfish/v1",
		ODataType:      "#ServiceRoot.v1_15_0.ServiceRoot",
		ID:             "RootService",
		Name:           "Root Service",
		RedfishVersion: "1.17.0",
		UUID:           "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Systems:        Link{ODataID: "/redfish/v1/Systems"},
		Chassis:        Link{ODataID: "/redfish/v1/Chassis"},
		Managers:       Link{ODataID: "/redfish/v1/Managers"},
		AccountService: Link{ODataID: "/redfish/v1/AccountService"},
		SessionService: Link{ODataID: "/redfish/v1/SessionService"},
		EventService:   Link{ODataID: "/redfish/v1/EventService"},
	})
}
