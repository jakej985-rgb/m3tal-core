#!/usr/bin/env bash
# Launch the M3TAL Core web GUI in a standalone branded app window.
# Prefers Chromium-based --app mode with a dedicated profile and WM class,
# then Firefox with a chromeless dedicated profile, falling back to xdg-open.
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
    echo "m3tal-gui: /etc/m3tal/.env is not readable; using port ${PORT}" >&2
    echo "m3tal-gui: set API_PORT or ${CONFIG_DIR}/gui.env to override" >&2
fi

URL="${1:-http://localhost:${PORT}/gui/}"
PROFILE_DIR="${CONFIG_DIR}/browser-profile"

CHROMIUM_BROWSERS=(
    google-chrome
    google-chrome-stable
    chromium
    chromium-browser
    brave-browser
    brave
    microsoft-edge
    microsoft-edge-stable
    vivaldi
    vivaldi-stable
    opera
)

for browser in "${CHROMIUM_BROWSERS[@]}"; do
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

for ff in firefox firefox-esr librewolf; do
    if command -v "$ff" >/dev/null 2>&1; then
        FF_PROFILE="${CONFIG_DIR}/firefox-profile"
        mkdir -p "${FF_PROFILE}/chrome"
        if [[ ! -f "${FF_PROFILE}/user.js" ]]; then
            cat > "${FF_PROFILE}/user.js" <<'EOF'
user_pref("toolkit.legacyUserProfileCustomizations.stylesheets", true);
user_pref("browser.tabs.inTitlebar", 0);
user_pref("browser.shell.checkDefaultBrowser", false);
EOF
        fi
        if [[ ! -f "${FF_PROFILE}/chrome/userChrome.css" ]]; then
            cat > "${FF_PROFILE}/chrome/userChrome.css" <<'EOF'
#TabsToolbar, #nav-bar, #PersonalToolbar { visibility: collapse !important; }
EOF
        fi
        exec "$ff" --no-remote --class=m3tal --name=m3tal --profile "$FF_PROFILE" --new-window "$URL"
    fi
done

exec xdg-open "$URL"
