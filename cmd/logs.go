package cmd

import (
	"fmt"

	"github.com/hucheng2014/dockwatch/core"
	"github.com/spf13/cobra"
)

var logsLines int
var logsFilter string

var logsCmd = &cobra.Command{
	Use:   "logs <container>",
	Short: "Show recent logs for a container (with optional filter)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		output, err := core.GetContainerLogs(args[0], logsLines, logsFilter)
		if err != nil {
			return err
		}

		if output == "" {
			if logsFilter != "" {
				fmt.Printf("No logs matching '%s' in last %d lines\n", logsFilter, logsLines)
			} else {
				fmt.Println("No logs found.")
			}
			return nil
		}

		fmt.Println(output)
		return nil
	},
}

func init() {
	logsCmd.Flags().IntVarP(&logsLines, "lines", "n", 50, "Number of log lines")
	logsCmd.Flags().StringVarP(&logsFilter, "filter", "f", "", "Filter logs by keyword (case-insensitive)")
}
