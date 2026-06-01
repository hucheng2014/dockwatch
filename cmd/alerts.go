package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/hucheng2014/dockwatch/core"
	"github.com/spf13/cobra"
)

var alertsProject string

var alertsCmd = &cobra.Command{
	Use:   "alerts",
	Short: "Show containers with issues (stopped, unhealthy, high resource usage)",
	RunE: func(cmd *cobra.Command, args []string) error {
		containers, err := core.ListContainers(alertsProject)
		if err != nil {
			return err
		}

		fmt.Printf("\n🚨 Alerts — %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

		var alerts []string

		// Check for stopped/unhealthy containers
		for _, c := range containers {
			state := strings.ToLower(c.State)
			if state == "exited" || state == "dead" {
				alerts = append(alerts, fmt.Sprintf("  🔴 %s is %s (%s)", c.Name, c.State, c.Status))
			} else if strings.Contains(strings.ToLower(c.Status), "unhealthy") {
				alerts = append(alerts, fmt.Sprintf("  ⚠️  %s is unhealthy (%s)", c.Name, c.Status))
			} else if state == "restarting" {
				alerts = append(alerts, fmt.Sprintf("  🔄 %s is restarting (%s)", c.Name, c.Status))
			}
		}

		// Check resource usage
		stats, err := core.GetStats()
		if err == nil {
			for _, s := range stats {
				cpu := parsePercent(s.CPU)
				mem := parsePercent(s.MemPerc)
				if cpu > 80 {
					alerts = append(alerts, fmt.Sprintf("  🔥 %s CPU at %s", s.Name, s.CPU))
				}
				if mem > 80 {
					alerts = append(alerts, fmt.Sprintf("  💾 %s memory at %s", s.Name, s.MemPerc))
				}
			}
		}

		if len(alerts) == 0 {
			fmt.Println("  ✓ All containers healthy, no alerts.")
		} else {
			for _, a := range alerts {
				fmt.Println(a)
			}
			fmt.Printf("\n  %d alert(s) found.\n", len(alerts))
		}
		fmt.Println()
		return nil
	},
}

func parsePercent(s string) float64 {
	s = strings.TrimSuffix(strings.TrimSpace(s), "%")
	var val float64
	fmt.Sscanf(s, "%f", &val)
	return val
}

func init() {
	alertsCmd.Flags().StringVarP(&alertsProject, "project", "p", "", "Filter by compose project name")
}
