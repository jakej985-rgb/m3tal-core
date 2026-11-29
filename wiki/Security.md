# Security

## Service Exposure & Transport

- `m3tal-api` serves plaintext HTTP on `API_PORT` (default `5050`) unless `M3TAL_TLS_CERT` and `M3TAL_TLS_KEY` are both configured.
- For remote access, enable TLS or place Core behind a trusted TLS-terminating reverse proxy or VPN.
- Public HTTP routes: `/`, `/gui/*`, `/plugins/{name}/*` (assets require auth), `/version`, `/api/v2/version`. All other `/api/v2/*` routes require authentication.

## Authentication & Token Scopes

Core accepts tokens via:
- `X-API-Token` header
- `Authorization: Bearer` header
- `m3tal_session` cookie (`HttpOnly`, `SameSite=Strict`; `Secure` when TLS is configured)

`?token=` query parameters on API requests are **not** accepted.

Server-generated API keys can be restricted with scopes (`*` or specific scopes):
- `system:read` / `system:write`
- `plugins:read` / `plugins:write`
- `settings:write`
- `keys:manage`
- `mesh:access`

Write scopes imply their corresponding read scopes.

## Plugin Trust Boundary

- Plugins run as subprocesses with the privileges of `m3tal-api` (root in the packaged systemd service). Only install plugins from trusted sources.
- When the SQLite state store is active, Core injects a dedicated scoped credential (`m3tal-plugin-runtime`: `system:read`, `plugins:read`, `plugins:write`) as `M3TAL_API_KEY` / `M3TAL_API_TOKEN`.
- Because plugins run under the same OS user, the scoped token limits accidental exposure rather than acting as an OS sandbox.

## WebSocket Origins

`/api/v2/ws/events` accepts same-origin requests and origins listed in `M3TAL_WS_ALLOWED_ORIGINS`. Non-browser clients without an `Origin` header are allowed.
