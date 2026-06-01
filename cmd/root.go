package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "dockwatch",
	Short: "Docker Compose health monitor and dashboard",
	Long:  `Dockwatch monitors your Docker Compose services, showing health status, resource usage, and alerts.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(watchCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(alertsCmd)
}
