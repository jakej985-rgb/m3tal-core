#!/usr/bin/env bash
# Launch the M3TAL Core web GUI in a standalone branded app window.
# Prefers Chromium-based --app mode with a dedicated profile and WM class,
# falling back to xdg-open if none is installed.
set -euo pipefail

PORT="5050"
if [[ -r /etc/m3tal/.env ]]; then
    env_port=$(awk -F= '/^[[:space:]]*API_PORT[[:space:]]*=/{print $2; exit}' /etc/m3tal/.env \
        | tr -d "[:space:]'\"")
    if [[ "$env_port" =~ ^[0-9]+$ ]] && (( env_port >= 1 && env_port <= 65535 )); then
        PORT="$env_port"
    fi
fi

URL="${1:-http://localhost:${PORT}/gui/}"
PROFILE_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/m3tal/browser-profile"

for browser in google-chrome chromium chromium-browser brave-browser; do
    if command -v "$browser" >/dev/null 2>&1; then
        mkdir -p "$PROFILE_DIR"
        exec "$browser" \
            "--app=${URL}" \
            --window-size=1280,850 \
            --class=m3tal \
            "--user-data-dir=${PROFILE_DIR}" \
            --no-first-run \
            --no-default-browser-check
    fi
done

exec xdg-open "$URL"
