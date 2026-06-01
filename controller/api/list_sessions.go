package api

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

// ListSessions godoc
//
// @Summary		List Sessions
// @Description	Returns all active sessions.
// @Tags			SessionService
// @Produce		json
// @Security		XAuthToken
// @Success		200	{object}	Collection
// @Failure		401	{object}	ErrorResponse
// @Router			/SessionService/Sessions [get]
func ListSessions(w http.ResponseWriter, r *http.Request) {
	sessions := storages.Exec().GetAllSessions()
	members := make([]Link, 0, len(sessions))
	for _, s := range sessions {
		members = append(members, Link{ODataID: s.ODataID})
	}
	writeJSON(w, http.StatusOK, Collection{
		ODataID:     "/redfish/v1/SessionService/Sessions",
		ODataType:   "#SessionCollection.SessionCollection",
		Name:        "Session Collection",
		Members:     members,
		MemberCount: len(members),
	})
}
