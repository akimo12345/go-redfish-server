package api

import "net/http"

type chassisOutput struct {
	ODataID     string      `json:"@odata.id"`
	ODataType   string      `json:"@odata.type"`
	ID          string      `json:"Id"`
	Name        string      `json:"Name"`
	ChassisType string      `json:"ChassisType"`
	Status      statusField `json:"Status"`
	Sensors     Link        `json:"Sensors"`
}

// GetChassis godoc
//
// @Summary		Get Chassis
// @Description	Returns a specific chassis resource.
// @Tags			Chassis
// @Produce		json
// @Security		XAuthToken
// @Param			chassisId	path	string	true	"Chassis ID"
// @Success		200	{object}	chassisOutput
// @Failure		401	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/Chassis/{chassisId} [get]
func GetChassis(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("chassisId") != "chassis" {
		writeError(w, http.StatusNotFound, "Chassis not found")
		return
	}
	writeJSON(w, http.StatusOK, chassisOutput{
		ODataID:     "/redfish/v1/Chassis/chassis",
		ODataType:   "#Chassis.v1_25_0.Chassis",
		ID:          "chassis",
		Name:        "System Chassis",
		ChassisType: "RackMount",
		Status:      statusField{State: "Enabled", Health: "OK"},
		Sensors:     Link{ODataID: "/redfish/v1/Chassis/chassis/Sensors"},
	})
}
