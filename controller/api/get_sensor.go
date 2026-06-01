package api

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

// GetSensor godoc
//
// @Summary		Get Sensor
// @Description	Returns a specific sensor reading with thresholds.
// @Tags			Chassis
// @Produce		json
// @Security		XAuthToken
// @Param			chassisId	path	string	true	"Chassis ID"
// @Param			sensorId	path	string	true	"Sensor ID"
// @Success		200	{object}	storages.Sensor
// @Failure		401	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Router			/Chassis/{chassisId}/Sensors/{sensorId} [get]
func GetSensor(w http.ResponseWriter, r *http.Request) {
	sensor := storages.Exec().GetSensor(r.PathValue("sensorId"))
	if sensor == nil {
		writeError(w, http.StatusNotFound, "Sensor not found")
		return
	}
	writeJSON(w, http.StatusOK, sensor)
}
