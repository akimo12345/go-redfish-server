package api

import "net/http"

// ListSystems godoc
//
// @Summary		List Computer Systems
// @Description	Returns the collection of managed computer systems.
// @Tags			Systems
// @Produce		json
// @Security		XAuthToken
// @Success		200	{object}	Collection
// @Failure		401	{object}	ErrorResponse
// @Router			/Systems [get]
func ListSystems(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Collection{
		ODataID:     "/redfish/v1/Systems",
		ODataType:   "#ComputerSystemCollection.ComputerSystemCollection",
		Name:        "Computer System Collection",
		Members:     []Link{{ODataID: "/redfish/v1/Systems/system"}},
		MemberCount: 1,
	})
}
