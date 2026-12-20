#!/usr/bin/env bash
# Run the Go test suite for this module's own packages only.
# Package selection lives in go-packages.sh; anything after the script name is
# passed straight to `go test` (-v, -race, -run Pattern, ...).
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT_DIR" || exit 1

packages=()
while IFS= read -r pkg; do
    [[ -n "$pkg" ]] || continue
    packages+=("$pkg")
done < <("$ROOT_DIR/scripts/go-packages.sh")

if [[ ${#packages[@]} -eq 0 ]]; then
    echo "error: go list found no packages of our own" >&2
    exit 1
fi

echo "go test: ${#packages[@]} package(s) of ours, vendored trees excluded"
printf '  %s\n' "${packages[@]}"

go test "$@" "${packages[@]}"
