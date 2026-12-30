# IBus engine memory with Hyprland Lua

Requires Hyprland 0.57+, a running IBus with global-engine mode and system
keyboard layout enabled, and the standard `ibus`, `hyprctl`, `flock`, and
`timeout` commands on PATH. Install the engines you want to use.

Copy `memory.lua` and `reconcile.sh` into a directory of your choice. Make
`reconcile.sh` executable with `chmod +x /path/to/reconcile.sh`. In
`hyprland.lua`, replace your existing engine-switching shortcut with:

```lua
dofile("/path/to/memory.lua")({
    reconcile = "/path/to/reconcile.sh",
    engines = { "xkb:us::eng", "rime", "typing-booster" },
})
```

Adjust the paths and engine names, using `ibus list-engine` to find them.
The first engine is the default for new applications. Ctrl+Space cycles the
list; you can set `key` to another Hyprland binding. Do not run the Go switcher
alongside this helper. Start IBus normally.

The application class determines the remembered engine. Each shortcut press while
an application owns focus advances its selection, including rapid presses.
A change of application restores its selection; the IBus candidate UI and
empty focus do not select an engine; the shortcut is a no-op in either case.
Other IBus controls still work but do not change the remembered selection.
Rime's internal schemas and ASCII mode are not managed. Memory resets on
Hyprland configuration reload and session
restart. The asynchronous worker serializes commands and reads the latest
desired engine; it does not block the compositor.

From the repository root, run `mise run test-ibus` (with Lua installed), or
run `lua contrib/ibus/memory_test.lua` and `sh contrib/ibus/reconcile_test.sh`
directly. These check cycle, application memory, and worker behavior.

The helper starts no daemon and needs no package-specific setup. Its source
files are available in the repository, independent of the Fcitx5 packages.

## Known limitations

The setter waits for IBus's D-Bus reply with the client deadline disabled
(`IBUS_TIMEOUT=2147483647`, GLib's `G_MAXINT` sentinel). The daemon retains
its own timeouts. This avoids releasing the lock while an accepted request
may still change the engine.

If the daemon remains connected but stops responding entirely, the setter
and subsequent workers can wait indefinitely. Hyprland remains responsive;
restart the unresponsive IBus service to release pending calls. IBus also
needs time to activate the input context, so typing before the switch
completes is not guaranteed.

A switch that fails is not recorded as successful; the intended selection
remains and the next focus change or shortcut may try again. A client timeout
on its own does not prove that daemon-side work has stopped.
