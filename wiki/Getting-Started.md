# Getting Started

This guide covers installing, configuring, and running **M3TAL Core** (`m3tal-api`).

## Prerequisites

- **OS**: Linux AMD64 (`Debian 12/13`, `Ubuntu 22.04/24.04`, `Linux Mint 21/22`, or compatible).
- **CPU Baseline**: Packaged binaries target `GOAMD64=v1` with `CGO_ENABLED=0` (compatible with older x86-64 CPUs such as Intel Core i5-750).
- **Browser**: Any modern browser for `/gui/`.
- Docker is **not** required for Core (only needed for container plugins like `m3tal-docker`).

## Install via APT

```bash
# Recommended one-line bootstrap installer
curl -fsSL https://jakej985-rgb.github.io/m3tal-apt-key/install.sh | sudo bash

# Or configure manually:
sudo install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://jakej985-rgb.github.io/m3tal-apt-key/public.key | sudo gpg --dearmor -o /etc/apt/keyrings/m3tal-archive-keyring.gpg
echo "deb [arch=amd64 signed-by=/etc/apt/keyrings/m3tal-archive-keyring.gpg] https://jakej985-rgb.github.io/m3tal-apt-key stable main" | sudo tee /etc/apt/sources.list.d/m3tal.list
sudo apt update && sudo apt install -y m3tal
```

## Configuration (`/etc/m3tal/.env`)

```bash
sudo nano /etc/m3tal/.env
```

Key settings:
- `API_PORT`: Web GUI and REST API port (default `5050`)
- `API_TOKEN`: Optional static bootstrap token (scoped keys can also be created in **Settings → API Keys**)
- `M3TAL_STATE_DB`: SQLite state path (default `/var/lib/m3tal/state.db` when present, otherwise `./data/state.db`)

## Running & Verifying

```bash
sudo systemctl status m3tal-api
sudo systemctl restart m3tal-api
journalctl -u m3tal-api -f
```

Open `http://localhost:5050/gui/` (or `http://<server-ip>:5050/gui/`), or test the API:

```bash
curl -H "X-API-Token: <your-key>" http://localhost:5050/api/v2/system/stats
```
