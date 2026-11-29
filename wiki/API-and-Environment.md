# API & Environment

## API Surface (`/api/v2`)

All `/api/v2/*` routes (except `GET /api/v2/version`) require authentication via `X-API-Token`, `Authorization: Bearer`, or the `m3tal_session` HttpOnly cookie.

| Endpoint | Description |
|---|---|
| `GET /api/v2/version` | Core version metadata (public) |
| `GET /api/v2/system/stats` | Current host telemetry snapshot (CPU, RAM, GPU, disk, network) |
| `GET /api/v2/system/metrics` | Sliding-window metrics history |
| `GET /api/v2/system/health` | Host health (database and filesystem) |
| `GET /api/v2/system/processes` | Top host processes |
| `POST /api/v2/system/processes/{pid}/kill` | Terminate a host process |
| `GET /api/v2/system/specs` | OS, kernel, CPU, memory, GPU, and NIC inventory |
| `GET /api/v2/system/network` | Network interface counters |
| `GET /api/v2/ws/events` | WebSocket event stream |
| `GET/POST/DELETE /api/v2/auth/keys` | API key management |
| `GET /api/v2/plugins*` | Plugin discovery, lifecycle, collect, action, settings |
| `GET/POST /api/v2/settings*` | Core and plugin settings |
| `GET/POST/DELETE /api/v2/repositories*` | Plugin repositories |

Plugin UIs are mounted at `/plugins/{name}/`.

## Core Environment Variables

Variables are read from `/etc/m3tal/.env` (when packaged), local `.env` in development, or process environment:

| Variable | Default | Purpose |
|---|---|---|
| `API_PORT` | `5050` | TCP port for `/gui/`, `/api/v2/*`, and `/plugins/<name>/` |
| `API_TOKEN` | empty | Optional static bootstrap token with full API access |
| `M3TAL_STATE_DB` | `/var/lib/m3tal/state.db` or `./data/state.db` | SQLite database path for API keys and state |
| `M3TAL_TLS_CERT` / `M3TAL_TLS_KEY` | empty | When both are set, serves HTTPS directly via `ListenAndServeTLS` |
| `M3TAL_PLUGINS_DIR` | empty | Optional extra plugin directory scanned before standard paths |
| `M3TAL_PLUGINS_AUTOSTART` | enabled | Set to `0`/`false`/`no`/`off` to disable automatic plugin startup |
| `M3TAL_WS_ALLOWED_ORIGINS` | empty | Comma-separated extra `Origin` values allowed for `/api/v2/ws/events` |
| `XDG_RUNTIME_DIR` | runtime dir | Controls where runtime canonical plugin symlinks are created if needed |

## Plugin-Injected Environment

Core launches plugin subprocesses with a filtered environment (`PATH`, `HOME`, locale/`XDG_*`, non-secret `M3TAL_*`) and sets:

- `M3TAL_CORE_VERSION`
- `M3TAL_PLUGIN_DIR`
- `M3TAL_PROCESS_NAME`
- `M3TAL_API_KEY` (scoped `m3tal-plugin-runtime` key when SQLite state store is active)
- `M3TAL_API_TOKEN` (compatibility alias)
