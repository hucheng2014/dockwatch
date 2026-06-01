# dockwatch

Docker Compose health monitor and dashboard for the terminal. See container status, resource usage, and alerts at a glance.

## Features

- **Status overview** — all containers with state, health, and image info
- **Live watch** — auto-refreshing terminal dashboard
- **Resource stats** — CPU, memory, network I/O per container
- **Alerts** — detect stopped, unhealthy, or resource-heavy containers
- **Log viewer** — quick access to container logs with keyword filtering
- **Project filter** — scope to a specific docker-compose project
- **Single binary** — no dependencies, just Docker on the host

## Install

```bash
go install github.com/hucheng2014/dockwatch@latest
```

Or build from source:

```bash
git clone https://github.com/hucheng2014/dockwatch.git
cd dockwatch
go build -o dockwatch .
```

## Usage

### Status overview

```bash
dockwatch status
dockwatch status -s          # include resource stats
dockwatch status -p myproject # filter by compose project
```

Output:
```
📊 Containers: 9 total | 🟢 9 running

  NAME                      STATE        STATUS                         IMAGE
  ─────────────────────────────────────────────────────────────────────────────
  🟢 my-api                   running      Up 3 days (healthy)            my-api:latest
  🟢 my-db                    running      Up 3 days                      postgres:15
  🔴 my-worker                exited       Exited (1) 2 hours ago         my-worker:latest
```

### Live watch

```bash
dockwatch watch              # refresh every 5s
dockwatch watch -i 10        # refresh every 10s
dockwatch watch -p myproject # watch specific project
```

### Alerts

```bash
dockwatch alerts
```

Detects:
- Stopped/exited containers
- Unhealthy containers
- Containers restarting
- CPU usage > 80%
- Memory usage > 80%

### Container logs

```bash
dockwatch logs my-container           # last 50 lines
dockwatch logs my-container -n 100    # last 100 lines
dockwatch logs my-container -f error  # filter by keyword
```

## Requirements

- Docker CLI available in PATH
- Works with Docker Compose v1 and v2

## License

MIT
