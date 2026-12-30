---
sidebar_position: 5
---

# IBus Support (Hyprland Lua Helper)

For **Hyprland 0.57+**, an optional standalone Lua + shell helper under [`contrib/ibus/`](https://github.com/icyleaf/hypr-input-switcher/tree/main/contrib/ibus) provides per-application IBus engine memory using Hyprland's native Lua focus callbacks.

:::note
This helper is completely independent of the Go daemon and Fcitx5 packages. It does not use the YAML configuration, `layer_rules`, or desktop notifications. **Do not run the Go switcher alongside this helper.**
:::

---

## Prerequisites

- **Hyprland 0.57+** with Lua configuration support (`hyprland.lua`)
- **IBus** running normally with **global-engine mode** and **system keyboard layout** enabled
- Standard CLI tools on `PATH`: `ibus`, `hyprctl`, `flock`, and `timeout`
- Your desired IBus engines installed (find engine names with `ibus list-engine`)

---

## Setup

1. Copy [`memory.lua`](https://github.com/icyleaf/hypr-input-switcher/blob/main/contrib/ibus/memory.lua) and [`reconcile.sh`](https://github.com/icyleaf/hypr-input-switcher/blob/main/contrib/ibus/reconcile.sh) from `contrib/ibus/` into a directory of your choice.
2. Make `reconcile.sh` executable:

   ```bash
   chmod +x /path/to/reconcile.sh
   ```

3. In your `hyprland.lua`, replace your existing engine-switching shortcut with:

   ```lua
   dofile("/path/to/memory.lua")({
       reconcile = "/path/to/reconcile.sh",
       engines = { "xkb:us::eng", "rime", "typing-booster" },
   })
   ```

   Adjust the file paths and `engines` list to match your setup:
   - The **first engine** in `engines` is used as the default for new applications.
   - `Ctrl+Space` cycles through the list by default; you can pass `key = "..."` to use another Hyprland binding.

---

## How It Works

- **Per-Application Memory**: Remembered selections are keyed by application window `class`. Switching focus to an application restores its last selected engine.
- **Compositor-Owned Shortcut**: Each shortcut press while an application has focus advances its selection, including rapid consecutive presses while a previous engine is still loading.
- **Transient Focus Filtering**: Empty focus, windows without a valid class, and the IBus candidate UI (`ibus-ui-gtk3` / `Ibus-ui-gtk3`) are ignored; pressing the shortcut in those states is a no-op.
- **Serialized Async Worker**: `reconcile.sh` acquires a per-instance `flock` lock and queries the latest desired engine via `hyprctl repl` *after* acquiring the lock, preventing stale focus events from overwriting newer selections without blocking the compositor.

---

## Testing

From the repository root, run:

```bash
mise run test-ibus
```

Or run the Lua and shell test suites directly (requires `lua` and standard shell tools):

```bash
lua contrib/ibus/memory_test.lua
sh contrib/ibus/reconcile_test.sh
```

---

## Known Limitations

- **No Daemon / Tray Sync**: Other IBus controls still work, but changes made outside the configured shortcut (e.g., via the system tray) are not tracked.
- **Session-Local State**: Remembered per-app engines reset on Hyprland configuration reload and session restart.
- **Rime Sub-Modes**: Rime's internal schemas and ASCII mode are not managed by this helper.
- **D-Bus Reply Waiting**: `reconcile.sh` disables the GDBus client deadline (`IBUS_TIMEOUT=2147483647`, GLib's `G_MAXINT` sentinel) so the lock is not released while the IBus daemon may still be applying a pending switch. If `ibus-daemon` remains connected but stops responding entirely, queued workers can wait indefinitely (Hyprland itself remains responsive; restart the unresponsive IBus service to release pending calls).
- **Input Context Activation**: IBus needs time to activate the input context after an engine change, so typing before the switch completes is not guaranteed.
- **Failed Switches**: A failed switch is not recorded as successful; the intended selection remains and the next focus change or shortcut press will retry.
