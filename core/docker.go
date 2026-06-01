package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Container represents a Docker container's status
type Container struct {
	ID      string `json:"ID"`
	Name    string `json:"Names"`
	Image   string `json:"Image"`
	Status  string `json:"Status"`
	State   string `json:"State"`
	Ports   string `json:"Ports"`
	Created string `json:"CreatedAt"`
}

// ContainerStats holds resource usage info
type ContainerStats struct {
	Name     string
	CPU      string
	MemUsage string
	MemPerc  string
	NetIO    string
	BlockIO  string
}

// HealthStatus represents overall health
type HealthStatus struct {
	Total     int
	Running   int
	Stopped   int
	Unhealthy int
}

// ListContainers returns all containers (optionally filtered by compose project)
func ListContainers(project string) ([]Container, error) {
	args := []string{"ps", "-a", "--format", "{{json .}}"}
	if project != "" {
		args = append([]string{"compose", "-p", project, "ps", "-a", "--format", "{{json .}}"}, )
		// Use docker compose ps instead
		args = []string{"ps", "-a", "--format", "{{json .}}", "--filter", fmt.Sprintf("label=com.docker.compose.project=%s", project)}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "docker", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("docker command failed: %w", err)
	}

	var containers []Container
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		var c Container
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			continue
		}
		containers = append(containers, c)
	}
	return containers, nil
}

// GetStats returns resource usage for running containers
func GetStats() ([]ContainerStats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "docker", "stats", "--no-stream", "--format",
		"{{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}\t{{.NetIO}}\t{{.BlockIO}}").Output()
	if err != nil {
		return nil, fmt.Errorf("docker stats failed: %w", err)
	}

	var stats []ContainerStats
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 6 {
			continue
		}
		stats = append(stats, ContainerStats{
			Name:     parts[0],
			CPU:      parts[1],
			MemUsage: parts[2],
			MemPerc:  parts[3],
			NetIO:    parts[4],
			BlockIO:  parts[5],
		})
	}
	return stats, nil
}

// GetHealth returns overall health summary
func GetHealth(containers []Container) HealthStatus {
	h := HealthStatus{Total: len(containers)}
	for _, c := range containers {
		switch strings.ToLower(c.State) {
		case "running":
			if strings.Contains(strings.ToLower(c.Status), "unhealthy") {
				h.Unhealthy++
			} else {
				h.Running++
			}
		default:
			h.Stopped++
		}
	}
	return h
}

// GetContainerLogs returns recent logs for a container
func GetContainerLogs(name string, lines int, filter string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	args := []string{"logs", "--tail", fmt.Sprintf("%d", lines), name}
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker logs failed: %w", err)
	}

	result := string(out)
	if filter != "" {
		var filtered []string
		for _, line := range strings.Split(result, "\n") {
			if strings.Contains(strings.ToLower(line), strings.ToLower(filter)) {
				filtered = append(filtered, line)
			}
		}
		result = strings.Join(filtered, "\n")
	}
	return result, nil
}
