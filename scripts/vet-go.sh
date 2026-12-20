#!/usr/bin/env bash
# Run go vet over this module's own packages only.
# Package selection lives in go-packages.sh; flags after the script name are
# passed straight to `go vet`.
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

echo "go vet: ${#packages[@]} package(s) of ours, vendored trees excluded"
printf '  %s\n' "${packages[@]}"

go vet "$@" "${packages[@]}"
