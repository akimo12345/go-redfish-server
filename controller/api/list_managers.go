package api

import "net/http"

// ListManagers godoc
//
// @Summary		List Managers
// @Description	Returns the collection of BMC managers.
// @Tags			Managers
// @Produce		json
// @Security		XAuthToken
// @Success		200	{object}	Collection
// @Failure		401	{object}	ErrorResponse
// @Router			/Managers [get]
func ListManagers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Collection{
		ODataID:     "/redfish/v1/Managers",
		ODataType:   "#ManagerCollection.ManagerCollection",
		Name:        "Manager Collection",
		Members:     []Link{{ODataID: "/redfish/v1/Managers/bmc"}},
		MemberCount: 1,
	})
}
