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
# Let IBus use its native D-Bus timeout; killing the CLI does not cancel an accepted request.
current=$(ibus engine) || current=
if [ "$target" != "$current" ]; then
    ibus engine "$target"
    test "$(ibus engine)" = "$target"
fi
