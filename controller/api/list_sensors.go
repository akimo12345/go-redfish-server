package api

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

// ListSensors godoc
//
// @Summary		List Sensors
// @Description	Returns the collection of sensors for a chassis.
// @Tags			Chassis
// @Produce		json
// @Security		XAuthToken
// @Param			chassisId	path	string	true	"Chassis ID"
// @Success		200	{object}	Collection
// @Failure		401	{object}	ErrorResponse
// @Router			/Chassis/{chassisId}/Sensors [get]
func ListSensors(w http.ResponseWriter, r *http.Request) {
	sensors := storages.Exec().GetAllSensors()
	members := make([]Link, 0, len(sensors))
	for _, s := range sensors {
		members = append(members, Link{ODataID: s.ODataID})
	}
	writeJSON(w, http.StatusOK, Collection{
		ODataID:     "/redfish/v1/Chassis/chassis/Sensors",
		ODataType:   "#SensorCollection.SensorCollection",
		Name:        "Sensor Collection",
		Members:     members,
		MemberCount: len(members),
	})
}
