package api

import "net/http"

// ResetActionInfo godoc
//
// @Summary		Get Reset Action Info
// @Description	Returns the allowable reset types for the system.
// @Tags			Systems
// @Produce		json
// @Security		XAuthToken
// @Param			systemId	path	string	true	"System ID"
// @Success		200	{object}	object
// @Failure		401	{object}	ErrorResponse
// @Router			/Systems/{systemId}/ResetActionInfo [get]
func ResetActionInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"@odata.id":   "/redfish/v1/Systems/system/ResetActionInfo",
		"@odata.type": "#ActionInfo.v1_4_0.ActionInfo",
		"Id":          "ResetActionInfo",
		"Name":        "Reset Action Info",
		"Parameters": []map[string]interface{}{{
			"Name":            "ResetType",
			"Required":        true,
			"DataType":        "String",
			"AllowableValues": []string{"On", "ForceOff", "GracefulShutdown", "ForceRestart", "GracefulRestart", "PowerCycle"},
		}},
	})
}
