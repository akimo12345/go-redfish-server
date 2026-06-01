package api

import (
	"net/http"
	"time"
)

type managerOutput struct {
	ODataID         string      `json:"@odata.id"`
	ODataType       string      `json:"@odata.type"`
	ID              string      `json:"Id"`
	Name            string      `json:"Name"`
	ManagerType     string      `json:"ManagerType"`
	PowerState      string      `json:"PowerState"`
	Model           string      `json:"Model"`
	FirmwareVersion string      `json:"FirmwareVersion"`
	DateTime        string      `json:"DateTime"`
	Status          statusField `json:"Status"`
}

// GetManager godoc
//
// @Summary		Get Manager
// @Description	Returns a specific BMC manager resource.
// @Tags			Managers
// @Produce		json
// @Security		XAuthToken
// @Param			managerId	path	string	true	"Manager ID"
// @Success		200	{object}	managerOutput
// @Failure		401	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/Managers/{managerId} [get]
func GetManager(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("managerId") != "bmc" {
		writeError(w, http.StatusNotFound, "Manager not found")
		return
	}
	writeJSON(w, http.StatusOK, managerOutput{
		ODataID:         "/redfish/v1/Managers/bmc",
		ODataType:       "#Manager.v1_15_0.Manager",
		ID:              "bmc",
		Name:            "Go Redfish BMC",
		ManagerType:     "BMC",
		PowerState:      "On",
		Model:           "GoRedfishServer",
		FirmwareVersion: "1.0.0",
		DateTime:        time.Now().Format(time.RFC3339),
		Status:          statusField{State: "Enabled", Health: "OK"},
	})
}
