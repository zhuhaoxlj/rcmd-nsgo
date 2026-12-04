#!/bin/sh
set -eu

export XDG_SESSION_TYPE=x11
XDG_DATA_HOME=$(mktemp -d)
export XDG_DATA_HOME
unset WAYLAND_DISPLAY

cleanup() {
    if [ -n "${app:-}" ]; then
        cat "$XDG_DATA_HOME/app.log"
        kill "$app" 2>/dev/null || true
    fi
    if [ -n "${terminal:-}" ]; then
        kill "$terminal" 2>/dev/null || true
    fi
    rm -rf "$XDG_DATA_HOME"
}
trap cleanup EXIT

settings="$XDG_DATA_HOME/dev.mark.rcmdnsgo"
mkdir -p "$settings"
cat > "$settings/storage.json" <<'EOF'
{"settings":"{\"assignments\":{\"z\":\"rcmdtesttarget\"}}"}
EOF

openbox >/dev/null 2>&1 &
timeout 10 sh -c 'until xprop -root _NET_SUPPORTING_WM_CHECK | grep -q "window id #"; do sleep 0.1; done'
xterm -class RcmdTestTarget -T rcmd-test-target -e sleep 60 &
terminal=$!
target=$(timeout 10 xdotool search --sync --onlyvisible --name '^rcmd-test-target$')
rcmd-nsgo > "$XDG_DATA_HOME/app.log" 2>&1 &
app=$!
settings_window=$(timeout 15 xdotool search --sync --onlyvisible --name '^rcmd-nsgo$')
timeout 10 xdotool windowactivate --sync "$settings_window"

for attempt in 1 2 3 4 5; do
    # Use Xorg's physical Right Alt keycode. The Alt_R keysym makes
    # xdotool synthesize a Left Alt press as well on the default keymap.
    xdotool keydown 108 key z keyup 108
    sleep 0.3
    if [ "$(xdotool getactivewindow)" = "$target" ]; then
        echo 'Right Alt + Z focused the configured target.'
        kill -0 "$app"
        exit 0
    fi
done
echo 'Right Alt + Z did not focus the configured target.' >&2
exit 1
