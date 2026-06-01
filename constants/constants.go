package constants

const (
	// AppName is the application display name.
	AppName = "GoRedfishServer"
	// Version is the current release version.
	Version = "1.0.0"
	// APIVersion is the Redfish protocol version.
	APIVersion = "1.17.0"
	// RedfishBase is the base path for all Redfish routes.
	RedfishBase = "/redfish/v1"

	// ConfigPath is the default directory for config files.
	ConfigPath = "etc"
	// ConfigFileName is the default config file name.
	ConfigFileName = "config.yaml"

	// Controller layer identifier for logging.
	Controller     = "Controller"
	ControllerWork = "Controller Work"
	// Middleware layer identifier for logging.
	Middleware     = "Middleware"
	MiddlewareWork = "Middleware Work"
	// Storage layer identifier for logging.
	Storage     = "Storage"
	StorageWork = "Storage Work"

	// Header keys
	HdrAuthToken   = "X-Auth-Token"
	HdrSessionUser = "X-Session-User"
	HdrSessionRole = "X-Session-Role"

	// Roles
	RoleAdministrator = "Administrator"
	RoleOperator      = "Operator"
	RoleReadOnly      = "ReadOnly"

	// Power states
	PowerOn  = "On"
	PowerOff = "Off"

	// Reset types
	ResetOn               = "On"
	ResetForceOff         = "ForceOff"
	ResetGracefulShutdown = "GracefulShutdown"
	ResetForceRestart     = "ForceRestart"
	ResetGracefulRestart  = "GracefulRestart"
	ResetPowerCycle       = "PowerCycle"
)
