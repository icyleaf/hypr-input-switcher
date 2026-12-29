#!/bin/sh
set -eu
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
export XDG_RUNTIME_DIR="$root" HYPRLAND_INSTANCE_SIGNATURE=fixture
mkdir -p "$root/hypr/fixture" "$root/bin"
export PATH="$root/bin:$PATH" FIXTURE="$root"
cat > "$root/bin/hyprctl" <<'SCRIPT'
#!/bin/sh
cat "$FIXTURE/target"
SCRIPT
cat > "$root/bin/ibus" <<'SCRIPT'
#!/bin/sh
if [ "$#" = 1 ]; then
    cat "$FIXTURE/current"
    exit
fi
if [ "$2" = rime ] && [ -e "$FIXTURE/delay" ]; then
    rm "$FIXTURE/delay"
    touch "$FIXTURE/started"
    while [ ! -e "$FIXTURE/release" ]; do sleep .01; done
fi
printf '%s\n' "$2" > "$FIXTURE/current"
SCRIPT
chmod +x "$root/bin/"*
worker=contrib/ibus/reconcile.sh
printf '%s\n' xkb:us::eng > "$root/current"
printf '%s\n' rime > "$root/target"
touch "$root/delay"
"$worker" & first=$!
for _ in $(seq 1 100); do
    [ ! -e "$root/started" ] || break
    sleep .01
done
test -e "$root/started"
printf '%s\n' typing-booster > "$root/target"
"$worker" & second=$!
printf '%s\n' xkb:us::eng > "$root/target"
touch "$root/release"
wait "$first" "$second"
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
echo "IBus worker tests passed"
