package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/akimo12345/go-redfish-server/constants"
	"github.com/akimo12345/go-redfish-server/storages"
)

type resetInput struct {
	ResetType string `json:"ResetType" example:"ForceRestart"`
}

// ResetSystem godoc
//
// @Summary		Reset Computer System
// @Description	Perform a power action (On, ForceOff, GracefulShutdown, ForceRestart, GracefulRestart, PowerCycle).
// @Tags			Systems
// @Accept			json
// @Produce		json
// @Security		XAuthToken
// @Param			systemId	path	string	true	"System ID"
// @Param			body	body	resetInput	true	"Reset action"
// @Success		204	"No Content"
// @Failure		400	{object}	ErrorResponse
// @Failure		401	{object}	ErrorResponse
// @Failure		404	{object}	ErrorResponse
// @Failure		409	{object}	ErrorResponse
// @Router			/Systems/{systemId}/Actions/ComputerSystem.Reset [post]
func ResetSystem(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("systemId") != "system" {
		writeError(w, http.StatusNotFound, "System not found")
		return
	}

	var input resetInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	current := storages.Exec().GetPowerState()
	switch input.ResetType {
	case constants.ResetOn:
		if current == constants.PowerOn {
			writeError(w, http.StatusConflict, "System is already On")
			return
		}
		storages.Exec().SetPowerState(constants.PowerOn)

	case constants.ResetForceOff, constants.ResetGracefulShutdown:
		if current == constants.PowerOff {
			writeError(w, http.StatusConflict, "System is already Off")
			return
		}
		storages.Exec().SetPowerState(constants.PowerOff)

	case constants.ResetForceRestart, constants.ResetGracefulRestart, constants.ResetPowerCycle:
		storages.Exec().SetPowerState(constants.PowerOff)
		go func() {
			time.Sleep(2 * time.Second)
			storages.Exec().SetPowerState(constants.PowerOn)
		}()

	default:
		writeError(w, http.StatusBadRequest, "Invalid ResetType: "+input.ResetType)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
