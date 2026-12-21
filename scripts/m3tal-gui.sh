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

# Resolve packaged icon (prefer 256x256 PNG for XFCE/XApp/GTK window icons).
ICON_PATH=""
for candidate in \
    /usr/share/icons/hicolor/256x256/apps/m3tal.png \
    /usr/share/icons/hicolor/scalable/apps/m3tal.svg; do
    if [[ -f "$candidate" ]]; then
        ICON_PATH="$candidate"
        break
    fi
done

# Detect display server (wayland / x11 / unknown).
DISPLAY_SERVER="${XDG_SESSION_TYPE:-}"
DISPLAY_SERVER="${DISPLAY_SERVER,,}"
if [[ "$DISPLAY_SERVER" != "wayland" && "$DISPLAY_SERVER" != "x11" ]]; then
    if [[ -n "${WAYLAND_DISPLAY:-}" ]]; then
        DISPLAY_SERVER="wayland"
    elif [[ -n "${DISPLAY:-}" ]]; then
        DISPLAY_SERVER="x11"
    else
        DISPLAY_SERVER="unknown"
    fi
fi

# Detect desktop environment (cinnamon, xfce, mate, gnome, kde, sway, hyprland, ...).
DESKTOP_ENV="${XDG_CURRENT_DESKTOP:-${DESKTOP_SESSION:-}}"
DESKTOP_ENV="${DESKTOP_ENV,,}"

# Force GTK window icon on XApp-based desktops (Linux Mint Cinnamon/XFCE/MATE).
# Harmless no-op when libxapp is not loaded.
if [[ -n "$ICON_PATH" ]]; then
    export XAPP_FORCE_GTKWINDOW_ICON="$ICON_PATH"
fi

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

CHROMIUM_ARGS=(
    "--app=${URL}"
    --window-size=1280,850
    --class=m3tal
    "--user-data-dir=${PROFILE_DIR}"
    --no-first-run
    --no-default-browser-check
)
if [[ "$DISPLAY_SERVER" == "wayland" ]]; then
    CHROMIUM_ARGS+=(--ozone-platform-hint=auto)
fi

for browser in "${CHROMIUM_BROWSERS[@]}"; do
    if command -v "$browser" >/dev/null 2>&1; then
        mkdir -p "$PROFILE_DIR"
        exec "$browser" "${CHROMIUM_ARGS[@]}"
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
        if [[ "$DISPLAY_SERVER" == "wayland" ]]; then
            export MOZ_ENABLE_WAYLAND=1
        fi
        # Note: DESKTOP_ENV is recognized above; XFCE/Cinnamon/MATE use XAPP_FORCE_GTKWINDOW_ICON,
        # while GNOME/KDE/Wayland match StartupWMClass=m3tal via --class and --name.
        if [[ "$DESKTOP_ENV" == *kde* || "$DESKTOP_ENV" == *plasma* ]]; then
            export GTK_USE_PORTAL=1
        fi
        exec "$ff" --no-remote --class=m3tal --name=m3tal --profile "$FF_PROFILE" --new-window "$URL"
    fi
done

exec xdg-open "$URL"
