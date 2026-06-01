package cmd

import (
	"fmt"
	"strings"

	"github.com/hucheng2014/dockwatch/core"
	"github.com/spf13/cobra"
)

var statusProject string
var statusStats bool

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show container status overview",
	Aliases: []string{"s"},
	RunE: func(cmd *cobra.Command, args []string) error {
		containers, err := core.ListContainers(statusProject)
		if err != nil {
			return err
		}

		if len(containers) == 0 {
			fmt.Println("No containers found.")
			return nil
		}

		// Health summary
		health := core.GetHealth(containers)
		fmt.Printf("\n 📊 Containers: %d total | ", health.Total)
		if health.Running > 0 {
			fmt.Printf("🟢 %d running ", health.Running)
		}
		if health.Stopped > 0 {
			fmt.Printf("🔴 %d stopped ", health.Stopped)
		}
		if health.Unhealthy > 0 {
			fmt.Printf("⚠️  %d unhealthy ", health.Unhealthy)
		}
		fmt.Println()
		fmt.Println()

		// Container list
		fmt.Printf("  %-25s %-12s %-30s %s\n", "NAME", "STATE", "STATUS", "IMAGE")
		fmt.Printf("  %s\n", strings.Repeat("─", 85))
		for _, c := range containers {
			icon := stateIcon(c.State, c.Status)
			name := c.Name
			if len(name) > 24 {
				name = name[:24]
			}
			image := c.Image
			if len(image) > 30 {
				image = image[:30]
			}
			status := c.Status
			if len(status) > 29 {
				status = status[:29]
			}
			fmt.Printf("  %s %-24s %-12s %-30s %s\n", icon, name, c.State, status, image)
		}

		// Optional stats
		if statusStats {
			fmt.Println()
			stats, err := core.GetStats()
			if err != nil {
				fmt.Printf("  (stats unavailable: %v)\n", err)
			} else {
				fmt.Printf("  %-25s %-10s %-20s %-8s %s\n", "NAME", "CPU", "MEM", "MEM%", "NET I/O")
				fmt.Printf("  %s\n", strings.Repeat("─", 75))
				for _, s := range stats {
					name := s.Name
					if len(name) > 24 {
						name = name[:24]
					}
					fmt.Printf("  %-25s %-10s %-20s %-8s %s\n", name, s.CPU, s.MemUsage, s.MemPerc, s.NetIO)
				}
			}
		}

		fmt.Println()
		return nil
	},
}

func stateIcon(state, status string) string {
	switch strings.ToLower(state) {
	case "running":
		if strings.Contains(strings.ToLower(status), "unhealthy") {
			return "⚠️"
		}
		return "🟢"
	case "exited":
		return "🔴"
	case "restarting":
		return "🔄"
	case "paused":
		return "⏸️"
	default:
		return "⚪"
	}
}

func init() {
	statusCmd.Flags().StringVarP(&statusProject, "project", "p", "", "Filter by compose project name")
	statusCmd.Flags().BoolVarP(&statusStats, "stats", "s", false, "Include resource usage stats")
}
