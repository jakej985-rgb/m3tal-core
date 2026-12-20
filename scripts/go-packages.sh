#!/usr/bin/env bash
# Print the import paths of this module's own packages, one per line.
#
# Bare `go list ./...` includes Go code that npm tarballs vendor into the
# working tree (flatted ships gui/node_modules/flatted/golang/pkg/flatted).
# test-go.sh and vet-go.sh both read this list, so they cover the same set.
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT_DIR" || exit 1

# Directory names that only ever hold vendored third-party code.
EXCLUDE_RE='/(node_modules|vendor|\.go_compiler)/'

go list ./... | grep -Ev "$EXCLUDE_RE" || true
