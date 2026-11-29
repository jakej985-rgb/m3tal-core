# Development & Testing

## Prerequisites

- Go 1.25+
- Node.js 20+ and `npm`
- Linux AMD64 for `.deb` packaging (`nfpm` or `dpkg-deb`, optional Docker for `scripts/test-pkg.sh`)

## Repository Layout

```text
M3tal-core/
├── api/          # HTTP server, handlers, routes, WebSocket endpoint
├── core/         # events/, state/ (SQLite & API keys), system/ (telemetry)
├── gui/          # React/Vite embedded dashboard (gui/dist embedded via go:embed)
├── pkg/          # models/, plugins/, system/, version/
├── scripts/      # build, package, release, catalog, review helpers
├── packaging/    # systemd units and package metadata
└── docs/         # user and operator documentation
```

## Build & Run Locally

```bash
go mod download
make build
# or: ./scripts/build-go.sh

API_PORT=5051 API_TOKEN=dev-token ./m3tal-api
```

Debian-profile build (`GOAMD64=v1`, `CGO_ENABLED=0`):

```bash
VERSION=$(cat VERSION) ./scripts/build-go.sh debian
```

## Web GUI Development

```bash
cd gui
npm ci
npm run dev
```

Production GUI build (embedded into `m3tal-api` on `go build`):

```bash
cd gui && npm ci && npm run build
```

## Testing & Verification

```bash
gofmt -l .
go test ./...
go test -race ./...
```
