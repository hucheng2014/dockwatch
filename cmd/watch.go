package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/hucheng2014/dockwatch/core"
	"github.com/spf13/cobra"
)

var watchInterval int
var watchProject string

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Live-watch container status (refreshes periodically)",
	Aliases: []string{"w"},
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Watching containers... (Ctrl+C to stop)")
		fmt.Println()

		for {
			clearScreen()
			fmt.Printf("🐳 dockwatch — %s\n", time.Now().Format("15:04:05"))
			fmt.Println()

			containers, err := core.ListContainers(watchProject)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				health := core.GetHealth(containers)
				fmt.Printf("  Total: %d | 🟢 %d running | 🔴 %d stopped | ⚠️  %d unhealthy\n\n",
					health.Total, health.Running, health.Stopped, health.Unhealthy)

				fmt.Printf("  %-25s %-12s %s\n", "NAME", "STATE", "STATUS")
				fmt.Printf("  %s\n", strings.Repeat("─", 65))
				for _, c := range containers {
					icon := stateIcon(c.State, c.Status)
					name := c.Name
					if len(name) > 24 {
						name = name[:24]
					}
					fmt.Printf("  %s %-24s %-12s %s\n", icon, name, c.State, c.Status)
				}

				// Show stats
				stats, err := core.GetStats()
				if err == nil && len(stats) > 0 {
					fmt.Println()
					fmt.Printf("  %-25s %-10s %-20s %s\n", "NAME", "CPU", "MEMORY", "NET I/O")
					fmt.Printf("  %s\n", strings.Repeat("─", 65))
					for _, s := range stats {
						name := s.Name
						if len(name) > 24 {
							name = name[:24]
						}
						fmt.Printf("  %-25s %-10s %-20s %s\n", name, s.CPU, s.MemUsage, s.NetIO)
					}
				}
			}

			fmt.Printf("\n  Refreshing every %ds... (Ctrl+C to stop)\n", watchInterval)
			time.Sleep(time.Duration(watchInterval) * time.Second)
		}
	},
}

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func init() {
	watchCmd.Flags().IntVarP(&watchInterval, "interval", "i", 5, "Refresh interval in seconds")
	watchCmd.Flags().StringVarP(&watchProject, "project", "p", "", "Filter by compose project name")
}
