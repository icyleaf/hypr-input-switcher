#!/bin/sh
set -eu
root=$(mktemp -d)
# Release a blocked fixture even if an assertion fails.
trap 'touch "$root/release"; wait; rm -rf "$root"' EXIT
export XDG_RUNTIME_DIR="$root" HYPRLAND_INSTANCE_SIGNATURE=fixture
mkdir -p "$root/hypr/fixture" "$root/bin"
export PATH="$root/bin:$PATH" FIXTURE="$root"
cat > "$root/bin/hyprctl" <<'SCRIPT'
#!/bin/sh
if [ -e "$FIXTURE/started" ] && [ ! -e "$FIXTURE/release" ]; then
    touch "$FIXTURE/early_read"
fi
cat "$FIXTURE/target"
SCRIPT
cat > "$root/bin/ibus" <<'SCRIPT'
#!/bin/sh
if [ "$#" = 1 ]; then
    test -f "$FIXTURE/current" || exit 1
    cat "$FIXTURE/current"
    exit
fi
# Model the documented GDBus no-client-deadline contract for setters.
test "${IBUS_TIMEOUT:-}" = 2147483647 || exit 1
if [ -e "$FIXTURE/fail_set" ]; then exit 1; fi
if [ "$2" = rime ] && [ -e "$FIXTURE/delay" ]; then
    rm "$FIXTURE/delay"
    touch "$FIXTURE/started"
    while [ ! -e "$FIXTURE/release" ]; do sleep .01; done
fi
printf '%s\n' "$2" > "$FIXTURE/current"
SCRIPT
chmod +x "$root/bin/"*
worker=contrib/ibus/reconcile.sh
# A running daemon may not have a global engine yet.
printf '%s\n' xkb:us::eng > "$root/target"
"$worker"
test "$(cat "$root/current")" = xkb:us::eng
printf '%s\n' rime > "$root/target"
touch "$root/delay"
"$worker" & first=$!
for _ in $(seq 1 100); do
    [ ! -e "$root/started" ] || break
    sleep .01
done
test -e "$root/started"
# The later worker must not read its target while the first is in flight.
printf '%s\n' typing-booster > "$root/target"
"$worker" & second=$!
# An engine can take longer than three seconds to load.
sleep 4
test ! -e "$root/early_read"
printf '%s\n' xkb:us::eng > "$root/target"
touch "$root/release"
wait "$first"
wait "$second"
test "$(cat "$root/current")" = xkb:us::eng
# A null or malformed target is not a switch command.
: > "$root/target"
"$worker"
printf '%s\n' 'bad name' > "$root/target"
"$worker"
test "$(cat "$root/current")" = xkb:us::eng
printf '%s\n' typing-booster > "$root/target"
"$worker"
test "$(cat "$root/current")" = typing-booster
# A failed set must report failure, and a later reconciliation can retry.
touch "$root/fail_set"
printf '%s\n' rime > "$root/target"
if "$worker"; then
    echo "failed set reported success" >&2
    exit 1
fi
test "$(cat "$root/current")" = typing-booster
rm "$root/fail_set"
"$worker"
test "$(cat "$root/current")" = rime
echo "IBus worker tests passed"
