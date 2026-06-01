package configs

import "github.com/spf13/viper"

func init() {
	// Server
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8443)

	// Admin account
	viper.SetDefault("admin.username", "admin")
	viper.SetDefault("admin.password", "Passw0rd!")
	viper.SetDefault("admin.role", "Administrator")

	// Sensor simulation
	viper.SetDefault("sensor.interval_seconds", 5)
	viper.SetDefault("sensor.temperature_fluctuation", 2.0)
	viper.SetDefault("sensor.fan_fluctuation", 200.0)

	// Session
	viper.SetDefault("session.timeout_seconds", 3600)

	// Account policy
	viper.SetDefault("account.min_password_length", 8)
	viper.SetDefault("account.max_password_length", 20)

	// BMC metadata
	viper.SetDefault("bmc.uuid", "a1b2c3d4-e5f6-7890-abcd-ef1234567890")
	viper.SetDefault("bmc.firmware_version", "1.0.0")
	viper.SetDefault("bmc.model", "GoRedfishServer")
}
