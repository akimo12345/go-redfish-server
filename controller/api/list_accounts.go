package api

import (
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

// ListAccounts godoc
//
// @Summary		List Accounts
// @Description	Returns the collection of user accounts.
// @Tags			AccountService
// @Produce		json
// @Security		XAuthToken
// @Success		200	{object}	Collection
// @Failure		401	{object}	ErrorResponse
// @Router			/AccountService/Accounts [get]
func ListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts := storages.Exec().GetAllAccounts()
	members := make([]Link, 0, len(accounts))
	for _, acc := range accounts {
		members = append(members, Link{ODataID: acc.ODataID})
	}
	writeJSON(w, http.StatusOK, Collection{
		ODataID:     "/redfish/v1/AccountService/Accounts",
		ODataType:   "#ManagerAccountCollection.ManagerAccountCollection",
		Name:        "Accounts Collection",
		Members:     members,
		MemberCount: len(members),
	})
}
