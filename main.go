package main

import (
	"github.com/akimo12345/go-redfish-server/cmd"
	_ "github.com/akimo12345/go-redfish-server/configs"
	_ "github.com/akimo12345/go-redfish-server/docs"
)

// @title			Go Redfish Mock Server API
// @version		1.0.0
// @description	A lightweight Redfish API mock server simulating a BMC (Baseboard Management Controller).
// @description	Supports Systems, Chassis, Managers, Sensors, Account/Session management, and SSE events.

// @contact.name	OCIS Team
// @contact.email	ocis_admin@asus.com

// @host		localhost:8443
// @BasePath	/redfish/v1

// @securityDefinitions.apikey	XAuthToken
// @in							header
// @name						X-Auth-Token
// @description					Session token obtained from POST /redfish/v1/SessionService/Sessions

func main() {
	cmd.Execute()
}
