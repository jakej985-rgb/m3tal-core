# M3TAL Core Wiki

Welcome to the official wiki for **M3TAL Core** (`jakej985-rgb/m3tal-core`) — a Go-native **Web Dashboard, System Monitor, and Plugin Host Supervisor** for Linux desktops and servers.

## Ecosystem Boundary

M3TAL Core strictly limits its scope to:
- The embedded React/Vite Web GUI (`/gui/`)
- Host hardware & system telemetry (CPU, RAM, NVIDIA GPU, thermals, storage mounts, network, top processes)
- Core settings & scoped API key management
- External plugin discovery, supervision (JSON-RPC 2.0 `stdio`), and UI mounting (`/plugins/<name>/`)

External workloads (Docker, Compose, Mesh federation, Traefik, VPN, Samba/NFS, AI, benchmarks) live as external plugins in [`m3tal-plugins`](https://github.com/jakej985-rgb/m3tal-plugins).

## Quick Install (Debian / Ubuntu / Linux Mint AMD64)

```bash
curl -fsSL https://jakej985-rgb.github.io/m3tal-apt-key/install.sh | sudo bash
sudo apt update && sudo apt install -y m3tal
```

Open `http://localhost:5050/gui/` after installation (`m3tal-api.service` starts automatically).

## User Manual

- [User Manual](User-Manual) — Complete Web GUI walkthrough (Dashboard, System Monitor, Plugins & Catalog, Settings, Upgrades, and Troubleshooting)
- [Getting Started](Getting-Started) — Installation, `/etc/m3tal/.env`, systemd service, and API smoke test

## Operator & Developer Guides

- [API & Environment](API-and-Environment) — `/api/v2` endpoints, authentication, and environment variables
- [Operations & Plugins](Operations-and-Plugins) — Service management, plugin discovery, lifecycle states, and backups
- [Security](Security) — Auth tokens, scoped API keys, plugin trust boundary, TLS, and WebSocket origins
- [Development & Testing](Development-and-Testing) — Building from source, Vite GUI dev, Go tests, and `GOAMD64=v1` baseline
- [Releasing](Releasing) — Version bumping, `.deb` packaging (`nfpm` / `dpkg-deb`), and `m3tal-apt-key` publishing
