package cmd

import (
	"fmt"
	"os"

	"github.com/akimo12345/go-redfish-server/constants"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile       string
	defaultConfig = constants.ConfigPath + "/" + constants.ConfigFileName
	rootCmd       = &cobra.Command{
		Use:   "redfish-server",
		Short: "Go Redfish Mock Server",
		Long:  "A lightweight Redfish API mock server simulating a BMC",
	}
)

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.AddCommand(NewServeCmd(), NewVersionCmd())
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", defaultConfig, "config file (default: etc/config.yaml)")
}

func initConfig() {
	viper.SetConfigType("yaml")
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	}

	if err := viper.MergeInConfig(); err != nil {
		fmt.Println("Warning:", err, "(using defaults)")
	}
}
