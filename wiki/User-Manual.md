# M3TAL Core User Manual

This manual is for end users and system administrators operating **M3TAL Core** through the Web GUI (`/gui/`).

---

## 1. Accessing & Signing In to the Web GUI

After installing `m3tal` (`sudo apt install -y m3tal`), open:

```text
http://localhost:5050/gui/
```

For remote machines on your LAN or VPN, use `http://<server-ip>:5050/gui/`.

- **Authentication**: If `API_TOKEN` is set in `/etc/m3tal/.env` or API keys have been created, enter your token when prompted. After the first authenticated request, the browser stores an `HttpOnly` `m3tal_session` cookie automatically (tokens are never saved to `localStorage`).
- **Reverse Proxy / TLS**: For remote exposure outside localhost, place `m3tal-api` behind a TLS-terminating reverse proxy or set `M3TAL_TLS_CERT` and `M3TAL_TLS_KEY` in `/etc/m3tal/.env`.

---

## 2. Dashboard (`/gui/`)

The **Dashboard** provides an at-a-glance overview of your host and installed plugins:

- **Host & Plugin Widgets**: Displays CPU, RAM, GPU, disk, network, and any widgets contributed by installed plugins (such as `m3tal-docker` or `m3tal-smart`).
- **Customizing the Layout**: Hide or rearrange widgets in the dashboard grid, restore individual hidden widgets, or click **Reset layout** to return to factory defaults.

---

## 3. System Monitor

The **System Monitor** view provides detailed, real-time host telemetry:

- **Live Auto-Refresh**: Toggles 3-second automatic polling, or click **Refresh** to sample immediately.
- **CPU & Memory**: Real-time utilization and sliding-window history graphs for Central Processor (CPU) and System Memory (RAM).
- **NVIDIA GPU & Thermals**: Core load, VRAM used/total, GPU model, and motherboard/sensor temperatures.
- **Storage & Network**: Physical disks, removable media, network mounts, interface counters, and full hardware specs (OS, kernel, CPU, memory, GPU, NICs).
- **Process Inspector**: Inspects top host processes (including command line) and allows terminating a process via **End Process** (with confirmation).

---

## 4. Plugins & Catalog

M3TAL Core runs in pure platform mode with zero built-in workload bloat. External features are installed as plugins from `m3tal-plugins`:

- **Managed Plugin Subprocesses**: View discovered plugins, their current state (`running`, `stopped`, `starting`, `degraded`, `crashed`), start/stop subprocesses, or uninstall plugins (with confirmation).
- **Catalog & Roadmap Tab**:
  - Poll the APT keyring for the latest plugin candidate versions.
  - Browse available, developing, and planned plugins.
  - Download official `.deb` packages directly or install via `apt`:
    ```bash
    sudo apt update && sudo apt install -y m3tal-plugin-docker-monitor
    ```
  - Installed plugins mount their own workspace tabs and dashboard widgets automatically.

---

## 5. Settings

The **Settings** page is organized into Core sections plus dynamic sections contributed by installed plugins:

- **General (`core_general`)**: Node identity, UI theme, and general preferences.
- **Connection (`core_connection`)**: API endpoint and connection settings.
- **API Keys (`core_apikeys`)**: Create, inspect, and revoke scoped API keys (`system:read`, `system:write`, `plugins:read`, `plugins:write`, `settings:write`, `keys:manage`, `mesh:access`, or `*`).
- **Repositories (`core_repositories`)**: Manage APT/plugin catalog repositories (`name`, `url`, `distribution`, `component`, `key_url`).
- **Plugin Settings**: Each installed plugin with the `settings` capability adds its own section under its category.

---

## 6. Upgrading M3TAL Core

1. Back up `/etc/m3tal/.env` (the package preserves existing `.env` files on upgrade):
   ```bash
   sudo cp /etc/m3tal/.env /etc/m3tal/.env.bak
   ```
2. Upgrade via APT:
   ```bash
   sudo apt update && sudo apt install -y --only-upgrade m3tal
   sudo systemctl restart m3tal-api
   ```
3. **Note on legacy `1.x` packages**: The current release stream is `0.x`. Because Debian treats `1.x` as newer than `0.x`, remove any legacy `1.x` `m3tal` package before installing the current `0.x` release.

---

## 7. Quick Troubleshooting

```bash
# Check service status and live logs
systemctl status m3tal-api
journalctl -u m3tal-api -f

# Verify API health
curl -s http://localhost:5050/api/v2/version
curl -H "X-API-Token: <key>" http://localhost:5050/api/v2/system/health
```

- **GUI won't load**: Confirm `m3tal-api` is listening (`ss -tlnp | grep :5050`) and open `http://localhost:5050/gui/`.
- **Plugin missing after install**: Trigger rediscovery with `sudo kill -HUP $(systemctl show -p MainPID --value m3tal-api)` or `sudo systemctl restart m3tal-api`.
