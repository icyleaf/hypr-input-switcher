---
slug: hypr-input-switcher-0-7-0
title: "Hypr Input Switcher 0.7.0: Optional IBus Lua Helper for Hyprland 0.57+"
authors: [icyleaf]
tags: [release, announcement, ibus, hyprland]
date: 2026-12-30T09:45:00+09:00
---

We are pleased to announce the release of **Hypr Input Switcher v0.7.0**!

This release introduces an optional, standalone **IBus Lua helper** for **Hyprland 0.57+**, bringing per-application IBus engine memory without adding complexity to the Go daemon or changing the existing Fcitx5 workflow.

<!-- truncate -->

## Highlights in v0.7.0

### 1. Optional IBus Lua Helper (`contrib/ibus`)

For users running **IBus** on **Hyprland 0.57+**, `contrib/ibus/` provides a lightweight Lua + shell helper (`memory.lua` and `reconcile.sh`) powered by Hyprland's native Lua focus callbacks:

- **Per-Application Engine Memory**: Remembers your selected IBus engine per window `class` and restores it when switching back to that application.
- **Compositor-Owned Shortcut**: Uses a configurable Hyprland binding (`Ctrl+Space` by default) to cycle through your `engines` list, counting rapid presses even while a previous engine is still loading.
- **Transient Focus Filtering**: Ignores empty focus, windows without a valid class, and IBus's own candidate popup (`ibus-ui-gtk3` / `Ibus-ui-gtk3`) so composition is not interrupted.
- **Serialized Async Worker**: `reconcile.sh` uses a per-instance `flock` lock and reads the latest desired engine via `hyprctl repl` *after* acquiring the lock, preventing slow engine switches from overwriting newer selections without blocking the compositor.

```lua
dofile("/path/to/memory.lua")({
    reconcile = "/path/to/reconcile.sh",
    engines = { "xkb:us::eng", "rime", "typing-booster" },
})
```

See the [IBus Support Guide](/docs/ibus) for full setup instructions, testing (`mise run test-ibus`), and known limitations.

> **Note:** The core Go daemon, YAML configuration v3, `layer_rules`, and Fcitx5 behavior remain completely unchanged.

---

### 2. CI & Release Workflow Improvements

- Updated GitHub Actions workflows to use `ubuntu-24.04`, Node 24-compatible actions, and Go version matching from `go.mod`.
- Simplified GitHub release titles by removing the redundant project name prefix.

---

## Upgrade & Installation

The Go daemon binary can be installed or upgraded as usual:

- **Arch Linux (AUR)**: `paru -S hypr-input-switcher-bin`
- **GitHub Releases**: Download the latest archive from the [Releases page](https://github.com/icyleaf/hypr-input-switcher/releases/tag/0.7.0)
- **IBus Lua Helper**: Copy `contrib/ibus/memory.lua` and `contrib/ibus/reconcile.sh` from the repository and follow the [IBus Support Guide](/docs/ibus)
