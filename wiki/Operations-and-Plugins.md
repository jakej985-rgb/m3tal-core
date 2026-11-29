# Operations & Plugins

This guide covers day-to-day operation of `m3tal-api`, configuration paths, plugin discovery, lifecycle states, and backups.

## Service Management

```bash
sudo systemctl status m3tal-api
sudo systemctl start m3tal-api
sudo systemctl stop m3tal-api
sudo systemctl restart m3tal-api
journalctl -u m3tal-api -f
```

## Configuration & State Paths

| Purpose | Path |
|---|---|
| Environment config | `/etc/m3tal/.env` |
| Environment template | `/etc/m3tal/.env.example` |
| API key database | `M3TAL_STATE_DB` (`/var/lib/m3tal/state.db` or `./data/state.db`) |
| User settings | `~/.config/m3tal/core_settings.json` |
| Plugin configs | `~/.config/m3tal/plugins/<name>/config.json` |
| Custom repositories | `~/.config/m3tal/repositories.json` |
| API key export for plugins | `~/.config/m3tal/api_keys.json` (fallback `/etc/m3tal/api_keys.json`) |

## Plugin Discovery

Core scans these directories for `plugin.yaml` or `plugin.yml` (the process working directory is never searched):

1. `M3TAL_PLUGINS_DIR` (optional override, scanned first)
2. `~/.config/m3tal/plugins`
3. `/var/lib/m3tal/plugins`
4. `/usr/lib/m3tal/plugins`
5. `/etc/m3tal/plugins`

Reload discovery without restarting via `SIGHUP`:

```bash
sudo kill -HUP $(systemctl show -p MainPID --value m3tal-api)
```

## Plugin Process States & Lifecycle API

| State | Meaning |
|---|---|
| `stopped` | Not running |
| `starting` | Process launched; `m3tal.init` handshake in progress |
| `running` | Init handshake completed and RPC calls are available |
| `degraded` | Process is running but the init handshake failed |
| `crashed` | Process exited or failed before/during startup |

```bash
curl -H "X-API-Token: <key>" http://localhost:5050/api/v2/plugins
curl -X POST -H "X-API-Token: <key>" http://localhost:5050/api/v2/plugins/<name>/start
curl -X POST -H "X-API-Token: <key>" http://localhost:5050/api/v2/plugins/<name>/stop
curl -H "X-API-Token: <key>" http://localhost:5050/api/v2/plugins/<name>/collect
```

## State Database Backups

```bash
sudo cp /var/lib/m3tal/state.db /var/lib/m3tal/state.db.backup
```
