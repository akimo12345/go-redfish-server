package cmd

import (
	"github.com/akimo12345/go-redfish-server/server"
	"github.com/spf13/cobra"
)

// NewServeCmd creates the serve subcommand.
func NewServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the Redfish mock server",
		Long:  "Start the HTTP server with all Redfish API endpoints",
		Run: func(cmd *cobra.Command, args []string) {
			server.Run()
		},
	}
}
