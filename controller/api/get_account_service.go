package api

import "net/http"

type accountServiceOutput struct {
	ODataID           string `json:"@odata.id"`
	ODataType         string `json:"@odata.type"`
	ID                string `json:"Id"`
	Name              string `json:"Name"`
	MinPasswordLength int    `json:"MinPasswordLength"`
	MaxPasswordLength int    `json:"MaxPasswordLength"`
	Accounts          Link   `json:"Accounts"`
}

// GetAccountService godoc
//
// @Summary		Get Account Service
// @Description	Returns the Account Service resource with password policy.
// @Tags			AccountService
// @Produce		json
// @Security		XAuthToken
// @Success		200	{object}	accountServiceOutput
// @Failure		401	{object}	ErrorResponse
// @Router			/AccountService [get]
func GetAccountService(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, accountServiceOutput{
		ODataID:           "/redfish/v1/AccountService",
		ODataType:         "#AccountService.v1_15_0.AccountService",
		ID:                "AccountService",
		Name:              "Account Service",
		MinPasswordLength: 8,
		MaxPasswordLength: 20,
		Accounts:          Link{ODataID: "/redfish/v1/AccountService/Accounts"},
	})
}
