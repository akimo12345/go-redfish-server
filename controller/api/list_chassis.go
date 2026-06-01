package api

import "net/http"

// ListChassis godoc
//
// @Summary		List Chassis
// @Description	Returns the collection of chassis enclosures.
// @Tags			Chassis
// @Produce		json
// @Security		XAuthToken
// @Success		200	{object}	Collection
// @Failure		401	{object}	ErrorResponse
// @Router			/Chassis [get]
func ListChassis(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Collection{
		ODataID:     "/redfish/v1/Chassis",
		ODataType:   "#ChassisCollection.ChassisCollection",
		Name:        "Chassis Collection",
		Members:     []Link{{ODataID: "/redfish/v1/Chassis/chassis"}},
		MemberCount: 1,
	})
}
