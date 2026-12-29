#!/bin/sh
# Serialize engine requests and read the latest intent inside the lock.
set -eu
: "${XDG_RUNTIME_DIR:?}" "${HYPRLAND_INSTANCE_SIGNATURE:?}"
exec 9>"$XDG_RUNTIME_DIR/hypr/$HYPRLAND_INSTANCE_SIGNATURE/ibus-memory.lock"
flock -x 9
target=$(timeout 3s hyprctl repl 'print(hypr_input_switcher_ibus_target and hypr_input_switcher_ibus_target() or "")')
case "$target" in
    ''|*[!a-zA-Z0-9_.:-]*) exit 0 ;;
esac
current=$(ibus engine) || current=
if [ "$target" != "$current" ]; then
    # G_MAXINT disables GDBus's client timeout. Wait for IBus's own reply:
    # a client timeout would not cancel the daemon's pending engine change.
    IBUS_TIMEOUT=2147483647 ibus engine "$target"
    test "$(ibus engine)" = "$target"
fi
