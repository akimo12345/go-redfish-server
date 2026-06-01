package api

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/constants"
	"github.com/akimo12345/go-redfish-server/storages"
)

type systemOutput struct {
	ODataID    string        `json:"@odata.id"`
	ODataType  string        `json:"@odata.type"`
	ID         string        `json:"Id"`
	Name       string        `json:"Name"`
	PowerState string        `json:"PowerState"`
	Status     statusField   `json:"Status"`
	Actions    systemActions `json:"Actions"`
}

type statusField struct {
	State  string `json:"State"`
	Health string `json:"Health"`
}

type systemActions struct {
	Reset resetAction `json:"#ComputerSystem.Reset"`
}

type resetAction struct {
	Target     string `json:"target"`
	ActionInfo string `json:"@Redfish.ActionInfo"`
}

// GetSystem godoc
//
// @Summary		Get Computer System
// @Description	Returns a specific computer system resource with power state and actions.
// @Tags			Systems
// @Produce		json
// @Security		XAuthToken
// @Param			systemId	path	string	true	"System ID"
// @Success		200	{object}	systemOutput
// @Failure		401	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/Systems/{systemId} [get]
func GetSystem(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("systemId") != "system" {
		writeError(w, http.StatusNotFound, "System not found")
		return
	}

	ps := storages.Exec().GetPowerState()
	state := "Disabled"
	if ps == constants.PowerOn {
		state = "Enabled"
	}

	writeJSON(w, http.StatusOK, systemOutput{
		ODataID:    "/redfish/v1/Systems/system",
		ODataType:  "#ComputerSystem.v1_22_0.ComputerSystem",
		ID:         "system",
		Name:       "Managed System",
		PowerState: ps,
		Status:     statusField{State: state, Health: "OK"},
		Actions: systemActions{
			Reset: resetAction{
				Target:     "/redfish/v1/Systems/system/Actions/ComputerSystem.Reset",
				ActionInfo: "/redfish/v1/Systems/system/ResetActionInfo",
			},
		},
	})
}
