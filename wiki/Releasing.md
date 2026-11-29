# Releasing

Operator runbook for building, validating, and publishing a **M3TAL Core** Debian release.

## Package Identity

| Item | Value |
|---|---|
| Source repository | `jakej985-rgb/M3tal-core` |
| Debian package | `m3tal` |
| Binary | `/usr/bin/m3tal-api` |
| Architecture | `amd64` (`GOAMD64=v1`, `CGO_ENABLED=0`) |
| Service | `m3tal-api.service` |
| APT repository | `https://jakej985-rgb.github.io/m3tal-apt-key` (`stable main`) |

## Version Bumping

Keep `VERSION`, `gui/package.json`, `CHANGELOG.md`, and `pkg/version/version.go` synchronized using `scripts/bump-version.sh`:

```bash
./scripts/bump-version.sh check
./scripts/bump-version.sh auto    # or patch / minor / major / set <ver>
```

## Pre-Flight & `.deb` Packaging

```bash
gofmt -l .
go mod verify
go test ./...
./scripts/build-deb.sh
```

`build-deb.sh` builds `gui/dist`, compiles `m3tal-api` with the Debian profile, and produces `m3tal_<version>_amd64.deb` (using `nfpm` or `dpkg-deb`).

## CI & APT Ingestion

`.github/workflows/pub-deb.yml` builds, tests, publishes the GitHub Release asset, and dispatches the `.deb` to `jakej985-rgb/m3tal-apt-key` for GPG signing and APT indexing.
