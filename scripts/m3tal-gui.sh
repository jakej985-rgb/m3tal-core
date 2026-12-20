#!/usr/bin/env bash
# Launch the M3TAL Core web GUI in a standalone branded app window.
# Prefers Chromium-based --app mode with a dedicated profile and WM class,
# falling back to xdg-open if none is installed.
set -euo pipefail

read_port_from_file() {
    local file="$1"
    local val
    val=$(awk -F= '/^[[:space:]]*API_PORT[[:space:]]*=/{print $2; exit}' "$file" \
        | tr -d "[:space:]'\"")
    if [[ "$val" =~ ^[0-9]+$ ]] && (( val >= 1 && val <= 65535 )); then
        PORT="$val"
        return 0
    fi
    return 1
}

CONFIG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/m3tal"
PORT="5050"
if [[ "${API_PORT:-}" =~ ^[0-9]+$ ]] && (( API_PORT >= 1 && API_PORT <= 65535 )); then
    PORT="$API_PORT"
elif [[ -r "${CONFIG_DIR}/gui.env" ]] && read_port_from_file "${CONFIG_DIR}/gui.env"; then
    :
elif [[ -r /etc/m3tal/.env ]]; then
    read_port_from_file /etc/m3tal/.env || true
elif [[ -e /etc/m3tal/.env ]]; then
    echo "m3tal-gui: /etc/m3tal/.env is not readable; defaulting to port ${PORT} (set API_PORT or ${CONFIG_DIR}/gui.env to override)" >&2
fi

URL="${1:-http://localhost:${PORT}/gui/}"
PROFILE_DIR="${CONFIG_DIR}/browser-profile"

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
