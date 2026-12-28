<div align="center">
  <img src="docs/static/img/logo.svg" alt="Hypr Input Switcher" width="64" height="64">
  <h1>Hypr Input Switcher</h1>
</div>

# Hyprland Input Method Switcher

A smart input method switcher for Hyprland that automatically switches input methods based on the active window. Built with Go for performance and reliability.

## Features

- 🚀 **Automatic Input Method Switching**: Seamlessly switches input methods based on active application windows
- ⚙️ **Flexible Configuration**: YAML-based configuration with hot-reload support
- 🔔 **Rich Notification System**: Multiple notification backends with emoji support
- 🎯 **Pattern Matching**: Supports regex and string matching for window classes and titles
- 📁 **Hot Configuration Reload**: Watch configuration file changes and reload without restart
- 🛠 **Multiple Input Methods**: Fcitx5 (including Rime profiles) and IBus engines
- 📊 **Comprehensive Logging**: Configurable log levels with multiple output options
- 🌐 **Cross-Platform Icons**: Support for both emoji and traditional desktop icons
- 🎨 **Omarchy GUI Plugin**: Native Quickshell visual overlay for Omarchy 4.0 with live window picking and rule management

## Prerequisites

### Hyprland Requirements

This application is specifically designed for **Hyprland** and requires:

- **Hyprland** (any recent version)
- **hyprctl** command-line tool (comes with Hyprland)
- One of the supported input method frameworks:
  - **Fcitx5** (recommended)
  - **Rime** (can work with Fcitx5)

### Hyprland Configuration

To get the best experience, add the following to your Hyprland configuration (`~/.config/hypr/hyprland.conf`):

```ini
# Input method environment variables
env = GTK_IM_MODULE,fcitx
env = QT_IM_MODULE,fcitx
env = XMODIFIERS,@im=fcitx
env = SDL_IM_MODULE,fcitx
env = GLFW_IM_MODULE,ibus

# Auto-start input method
exec-once = fcitx5 -d  # For Fcitx5

# Auto-start hypr-input-switcher
exec-once = hypr-input-switcher

# Optional: Hyprland window rules for better input method handling
windowrulev2 = float,class:^(fcitx5-config-qt)$
windowrulev2 = float,class:^(org.fcitx.*)$
```

### Input Method Setup

#### For Fcitx5 (Recommended)

1. **Install Fcitx5:**

   ```bash
   # Arch Linux
   sudo pacman -S fcitx5 fcitx5-gtk fcitx5-qt fcitx5-configtool

   # Ubuntu/Debian
   sudo apt install fcitx5 fcitx5-frontend-gtk3 fcitx5-frontend-qt5 fcitx5-config-qt

   # Fedora
   sudo dnf install fcitx5 fcitx5-gtk fcitx5-qt fcitx5-configtool
   ```

2. **Install Input Methods:**

   ```bash
   # Chinese (Rime)
   sudo pacman -S fcitx5-rime  # Arch
   sudo apt install fcitx5-rime  # Ubuntu

   # Japanese
   sudo pacman -S fcitx5-mozc  # Arch
   sudo apt install fcitx5-mozc  # Ubuntu

   # Korean
   sudo pacman -S fcitx5-hangul  # Arch
   sudo apt install fcitx5-hangul  # Ubuntu
   ```

3. **Configure Fcitx5:**

   ```bash
   # Run configuration tool
   fcitx5-configtool

   # Add input methods you need
   # Set keyboard layout and input methods
   ```

## Supported Notification Systems

- **notify-send** (libnotify - GNOME, KDE, etc.)
- **dunstify** (Dunst notification daemon)
- **hyprctl** (Hyprland native notifications)
- **swaync-client** (Sway Notification Center)
- **mako** (Mako for Sway/Wayland)

## Installation

### Official Releases

Download the latest stable release from the [GitHub Releases page](https://github.com/icyleaf/hypr-input-switcher/releases).

```bash
# Download and install the latest release
curl -s https://api.github.com/repos/icyleaf/hypr-input-switcher/releases/latest \
  | grep "browser_download_url.*Linux_x86_64.tar.gz" \
  | cut -d : -f 2,3 \
  | tr -d \" \
  | wget -qi -

# Extract and install
tar -xzf hypr-input-switcher_Linux_x86_64.tar.gz
sudo cp hypr-input-switcher /usr/local/bin/
sudo chmod +x /usr/local/bin/hypr-input-switcher
```

### Development Snapshots

For testing the latest development version, you can download snapshot builds from GitHub Actions:

1. **Visit the [Actions page](https://github.com/icyleaf/hypr-input-switcher/actions/workflows/snapshot.yml)**
2. **Click on the latest successful build from the `main` branch**
3. **Download the artifact named `hypr-input-switcher-snapshot-YYYY-MM-DD`**
4. **Extract and install:**

   ```bash
   # Unzip the downloaded artifact
   unzip hypr-input-switcher-snapshot-*.zip

   # Install
   cd hypr-input-switcher-snapshot-*
   sudo cp hypr-input-switcher_linux_amd64_v1/hypr-input-switcher /usr/local/bin/
   sudo chmod +x /usr/local/bin/hypr-input-switcher
   ```

> **Note**: Snapshot builds require a GitHub account to download artifacts. These are automatically built from the latest `main` branch and may contain unstable features.

### Package Managers (WIP)

#### Arch Linux (AUR)

```bash
# Install from AUR using your preferred AUR helper
paru -S hypr-input-switcher-bin

# Or manually
git clone https://aur.archlinux.org/hypr-input-switcher-bin.git
cd hypr-input-switcher-bin
makepkg -si
```

#### APT (Debian/Ubuntu)

```bash
# Download the .deb package from releases
wget https://github.com/icyleaf/hypr-input-switcher/releases/latest/download/hypr-input-switcher_amd64.deb

# Install
sudo dpkg -i hypr-input-switcher_amd64.deb
sudo apt-get install -f  # Fix dependencies if needed
```

#### RPM (Fedora/RHEL/CentOS)

```bash
# Download the .rpm package from releases
wget https://github.com/icyleaf/hypr-input-switcher/releases/latest/download/hypr-input-switcher_x86_64.rpm

# Install
sudo rpm -i hypr-input-switcher_x86_64.rpm
```

### From Source

1. **Clone the repository:**

   ```bash
   git clone https://github.com/icyleaf/hypr-input-switcher.git
   cd hypr-input-switcher
   ```

2. **Install dependencies:**

   ```bash
   go mod tidy
   ```

3. **Build and install:**

   ```bash
   # System-wide installation
   mise run build
   sudo mise run install

   # Or user installation
   mise run install-dev
   ```

### Auto-start with Hyprland

Add to your Hyprland config (`~/.config/hypr/hyprland.conf`):

```ini
# Auto-start hypr-input-switcher
exec-once = hypr-input-switcher

# Or with custom config
exec-once = hypr-input-switcher --config=~/.config/hypr-input-switcher/my-config.yaml

# Or with debug logging
exec-once = hypr-input-switcher --log-level=debug --watch
```

## Quick Start

1. **Ensure Hyprland is running:**

   ```bash
   # Check if Hyprland is active
   echo $HYPRLAND_INSTANCE_SIGNATURE

   # Test hyprctl command
   hyprctl version
   ```

2. **Run with default settings:**

   ```bash
   hypr-input-switcher
   ```

3. **Run with custom configuration:**

   ```bash
   hypr-input-switcher --config=/path/to/your/config.yaml
   ```

4. **Enable hot-reload for development:**

   ```bash
   hypr-input-switcher --watch --log-level=debug
   ```

## Omarchy Plugin (GUI Management)

For users running the **[Omarchy](https://omarchy.org/)** Linux distribution (4.0+), an official visual rule configuration overlay is available: [**omarchy-hypr-input-switcher**](https://github.com/icyleaf/omarchy-hypr-input-switcher).

<div align="center">
  <img src="https://raw.githubusercontent.com/icyleaf/omarchy-hypr-input-switcher/main/preview.png" alt="Omarchy Plugin Preview" width="80%">
</div>

### Highlights

- 🪟 **Visual Rule Management**: View, add, edit, reorder, and remove window rules without manually editing YAML.
- 🎯 **Native Window Picker**: Click-to-pick any active window on screen using `slurp` to automatically populate class and title.
- ⌨️ **Input Method & Rime Schema Management**: Manage display names, backends, and inline Rime schemas.
- 🔍 **Live System Diagnostics**: Real-time status indicator showing binary, version, daemon process state, and a 1-click `▶ Start Service` button.
- ⚡ **Zero Runtime Dependencies**: 100% Pure Quickshell & JavaScript (No Python required).
- 💾 **Hot Sync**: Directly syncs to `~/.config/hypr-input-switcher/config.yaml` with instant hot-reloading.

### Quick Installation

```bash
# Install via Omarchy CLI
omarchy plugin install https://github.com/icyleaf/omarchy-hypr-input-switcher

# Or toggle the overlay directly once installed
omarchy-shell overlay toggle icyleaf.hypr-input-switcher
```

For more details, check out the [Omarchy Plugin Documentation](docs/docs/omarchy-plugin.md).

## Configuration

### Default Configuration Location

- **User config**: `~/.config/hypr-input-switcher/config.yaml`
- **System config**: `/etc/hypr-input-switcher/config.yaml`
- **Template**: [`configs/default.yaml`](configs/default.yaml) (copied to the user config on first run)

If no configuration file exists, a default one will be created automatically.

### Hyprland Window Class Detection

To find the correct window class names for your applications:

```bash
# Get current active window info
hyprctl activewindow

# List all windows with their classes
hyprctl clients

# Monitor window changes in real-time
hyprctl monitors
```

### Example Configuration

The full annotated template is [`configs/default.yaml`](configs/default.yaml). A condensed example:

```yaml
version: 3
description: Hyprland Input Method Switcher Configuration

# Input method definitions (supports full object, engine:profile, or plain engine shorthand)
input_methods:
  english:
    engine: keyboard-us
    display_name: English
    icon: 🇺🇸
  chinese:
    engine: msime
    display_name: 中文
    icon: 🇨🇳
  japanese:
    engine: rime
    profile: jaroomaji
    display_name: 日本語
    icon: 🇯🇵

# Application-specific rules (use hyprctl to find class names)
client_rules:
  - class: firefox # Firefox browser
    input_method: chinese
  - class: google-chrome # Chrome browser
    input_method: english
  - class: code # VS Code
    input_method: english
  - class: kitty # Kitty terminal
    input_method: english
  - class: org.wezfurlong.wezterm # WezTerm terminal
    input_method: english
  - class: "^(org.telegram.desktop)$" # Telegram (regex)
    input_method: chinese
  - class: ghostty # Preserve/restore terminal input method
    input_method: keep

# Layer-shell overlay rules (match by namespace, e.g. Omarchy plugins)
layer_rules:
  - namespace: omarchy-menu # Omarchy Launcher
    input_method: english
  - namespace: icyleaf-qalculator # icyleaf calculator
    input_method: english

# Default input method when no rules match ("keep" restores per-app memory)
default_input_method: keep

# Notification settings
notifications:
  enabled: true
  duration: 2000
  show_on_switch: true
  show_app_name: true
  icon_path: "~/.local/share/hypr-input-switcher/icons"
  methods:
    - hyprctl # Use Hyprland's native notifications first
    - notify-send # Fallback to libnotify
    - dunstify # Dunst notifications
  force_method: "" # Force specific method
  disabled_methods: [] # Disable specific methods
```

## Hyprland Integration

### Window Information

The application uses `hyprctl` to get window information:

> See the Hyprland wiki for the full reference:
> [Using hyprctl](https://wiki.hypr.land/configuring/core/advanced-configuration/using-hyprctl/)
> and [Window Rules](https://wiki.hypr.land/configuring/core/rules/window-rules/).

```bash
# Current active window
hyprctl activewindow -j

# All windows
hyprctl clients -j

# Monitor information
hyprctl monitors -j

# Workspace information
hyprctl workspaces -j
```

### Supported Window Properties

You can match windows based on:

- **class**: Application class name (most common)
- **title**: Window title (optional, supports regex)
- **address**: Window address (advanced usage)

### Layer Rules (Layer-shell Overlays)

Some tools are not windows at all. Omarchy plugins such as the calculator and
emoji picker are **layer-shell surfaces**: Hyprland anchors them to an output
instead of managing them as a toplevel window. That has two consequences:

- They never appear in `hyprctl clients` and can never become the active window,
  so a `windowrule` or a `client_rules` entry keyed on `class`/`title` will never
  match them.
- They are identified by their **namespace** instead, and Hyprland announces them
  on the event socket with `openlayer` / `closelayer`.

> Background: [Layer Rules](https://wiki.hypr.land/configuring/core/rules/layer-rules/)
> and [Using hyprctl](https://wiki.hypr.land/configuring/core/advanced-configuration/using-hyprctl/)
> in the Hyprland wiki.

Use `layer_rules` to switch the input method while such a surface is open. Each
rule matches one namespace **exactly** (no regex) and is evaluated before
`client_rules`, so an open overlay takes precedence over the window underneath.
When an overlay forces an input method, closing it restores the window's
input method. A `keep` overlay does not switch on open or close, so a manual
input method change made while it is open is retained.

```yaml
layer_rules:
  - namespace: icyleaf-qalculator # Raycast-style calculator overlay
    input_method: english
  - namespace: omarchy-emojis # Emoji picker overlay
    input_method: english
  - namespace: icyleaf-clipboard # `keep` lets the overlay inherit the IM
    input_method: keep
```

The same namespace can be open on several monitors at once; the rule stays in
effect until the last instance closes.

#### Finding Layer Namespaces

`layer_rules` matches the namespace, not the window class. To list the currently
open layer surfaces and their namespaces:

```bash
hyprctl layers
```

See the Hyprland wiki for the full [`hyprctl` command reference](https://wiki.hypr.land/configuring/core/advanced-configuration/using-hyprctl/).

To watch open/close events live:

```bash
# Replace with your own socket path
socat -u UNIX-CONNECT:"$XDG_RUNTIME_DIR/hypr/$HYPRLAND_INSTANCE_SIGNATURE/.socket2.sock" -
```

You will see lines such as `openlayer>>icyleaf-qalculator`. Common Omarchy
namespaces are `omarchy-bar`, `omarchy-background`, `omarchy-osd`, and the
per-plugin namespaces like `icyleaf-qalculator`.

### Finding Window Classes

Use these commands to identify window classes:

```bash
# Method 1: Get active window
hyprctl activewindow | grep "class:"

# Method 2: List all windows
hyprctl clients | grep -E "(class|title):"

# Method 3: Real-time monitoring
watch -n 1 'hyprctl activewindow | grep -E "(class|title):"'
```

Common application classes:

- **Browsers**: `firefox`, `google-chrome`, `chromium`
- **Terminals**: `kitty`, `alacritty`, `org.wezfurlong.wezterm`
- **Editors**: `code`, `nvim`, `emacs`
- **Communication**: `org.telegram.desktop`, `discord`, `slack`

## Command Line Usage

```bash
# Basic usage
hypr-input-switcher

# Specify configuration file
hypr-input-switcher --config=/path/to/config.yaml

# Enable hot-reload
hypr-input-switcher --watch

# Set log level
hypr-input-switcher --log-level=debug

# Force stdout logging
hypr-input-switcher --log-stdout

# Show version
hypr-input-switcher version

# Combine options
hypr-input-switcher --config=./my-config.yaml --watch --log-level=debug
```

### Environment Variables

All command line options can be set via environment variables:

```bash
export HYPR_INPUT_SWITCHER_CONFIG="/path/to/config.yaml"
export HYPR_INPUT_SWITCHER_LOG_LEVEL="debug"
export HYPR_INPUT_SWITCHER_WATCH="true"
export HYPR_INPUT_SWITCHER_LOG_STDOUT="true"

hypr-input-switcher
```

## Project Structure

```
hypr-input-switcher/
├── cmd/
│   └── hypr-input-switcher/
│       └── main.go              # Application entry point
├── internal/
│   ├── app/
│   │   └── app.go              # Main application logic
│   ├── config/
│   │   ├── config.go           # Configuration structures
│   │   └── manager.go          # Config management with hot-reload
│   ├── inputmethod/
│   │   ├── switcher.go         # Input method switching logic
│   │   ├── fcitx5.go          # Fcitx5 backend implementation
│   │   └── rime.go            # Rime backend implementation
│   └── notification/
│       └── notifier.go         # Multi-backend notification system
├── pkg/
│   └── logger/
│       └── logger.go           # Logging utilities
├── configs/
│   └── default.yaml            # Default configuration template
├── mise.toml                   # Tool versions and build/install tasks
├── go.mod                      # Go module definition
└── README.md                   # This file
```

## Advanced Features

### Hot Configuration Reload

Enable configuration hot-reload to modify settings without restarting:

```bash
hypr-input-switcher --watch
```

The application will automatically detect changes to the configuration file and reload settings in real-time.

### Pattern Matching

The application supports both regex and string matching for window classes and titles:

```yaml
client_rules:
  # Exact string match
  - class: firefox
    input_method: chinese

  # Regex pattern
  - class: "^(code|codium)$"
    input_method: english

  # Match both class and title
  - class: firefox
    title: ".*GitHub.*"
    input_method: english

  # Match terminals
  - class: "^(kitty|alacritty|wezterm)$"
    input_method: english
```

### Keeping the Current Input Method

Use the reserved value `keep` when a window should preserve whichever input
method is currently active. It does not need to be declared in `input_methods`
or `rime_schemas`.

```yaml
client_rules:
  # Keep the current input method when switching to Chrome
  - class: google-chrome
    input_method: keep

# Keep the current input method for every window not matched above
default_input_method: keep
```

### IBus

Use `backend: ibus` in a version 3 configuration to select IBus instead of
Fcitx5. The switcher uses the installed `ibus engine` command; start IBus
before the switcher and use global engine mode with the system keyboard
layout enabled in IBus preferences. Use `ibus list-engine` to find engine names.

```yaml
version: 3
description: IBus per-app memory
backend: ibus
default_input_method: english
input_methods:
  english:
    engine: "xkb:us::eng"
  chinese: rime
  portuguese: typing-booster
notifications:
  enabled: false
```

With no explicit rules, each application starts in English and restores its
last engine when revisited. Set the default to `keep` to inherit the
current engine on the first visit instead. Window and layer rules work as
before. The memory is per window class and lasts for the daemon's lifetime.

Use the object form (`engine:`) for IBus names containing colons. Configure
Rime schemas and Typing Booster dictionaries in IBus itself; switching
in-engine profiles, including Rime ASCII mode, is outside this backend's
scope. Existing Fcitx5 configurations do not need to change.

### How English Is Reached (Fcitx5)

English is the fcitx5 **inactive state**: switching to `english` deactivates
fcitx5 (`Controller1.Deactivate`), so keystrokes fall through to the keyboard
layout. To switch to a Rime-backed method, the switcher activates fcitx5, selects
the Rime schema, and the method becomes active again.

The fcitx5 controller keeps reporting the configured input method **name** even
while it is inactive (for example `CurrentInputMethod` still returns `rime`
after deactivation). The controller **state** (`Controller1.State`) is what
distinguishes the two:

| State | Meaning                    | Reported as |
|-------|----------------------------|-------------|
| `0`   | fcitx5 is not running      | `english`   |
| `1`   | running, input method idle | `english`   |
| `2`   | running, input method on   | `rime` / schema label |

Rime's ASCII mode (`Rime1.SetAsciiMode`) is intentionally not used: it is a
sticky state that fcitx5's own `Ctrl+Space` toggle does not clear, so leaving it
on traps the user in a keyboard-layout/ASCII loop.

### Custom Notification Methods

Configure notification priority and methods:

```yaml
notifications:
  methods:
    - hyprctl # Hyprland native (recommended for Hyprland)
    - swaync-client # SwayNC
    - dunstify # Dunst
    - notify-send # libnotify fallback
  force_method: "hyprctl" # Force Hyprland notifications
  disabled_methods: ["mako"] # Disable specific methods
```

## Development

### Running from Source

Tasks are defined in `mise.toml`. Run `mise tasks` to list them.

```bash
# Build and run with development config
mise run run-dev

# Build only
mise run build

# Run tests
mise run test

# Clean build artifacts
mise run clean
```

### Debugging

Enable debug logging to troubleshoot issues:

```bash
hypr-input-switcher --log-level=debug --log-stdout
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

### Development Setup

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Troubleshooting

### Common Issues

1. **"Hyprland is not running"**: Ensure you're running this inside a Hyprland session
2. **"hyprctl command not found"**: Install Hyprland or ensure it's in your PATH
3. **Configuration file not found**: The application will create a default config if none exists
4. **Input method not switching**:
   - Check if the input method names match your system configuration
   - Verify Fcitx5 is running: `ps aux | grep fcitx5`
   - Test manual switching: `fcitx5-remote -s rime`
5. **Notifications not showing**:
   - Verify your notification daemon is running
   - Test with: `hyprctl notify 1 2000 "rgb(ff1ea3)" "Test notification"`
6. **Window class not matching**: Use `hyprctl activewindow` to get correct class names

### Getting Help

- Check if Hyprland is running: `hyprctl version`
- Check the debug logs: `hypr-input-switcher --log-level=debug`
- Verify your configuration: `hypr-input-switcher --config=/path/to/config.yaml --log-level=debug`
- Test window detection: `watch -n 1 'hyprctl activewindow | grep class'`
- Open an issue on GitHub with logs and configuration details

### Hyprland-specific Debugging

```bash
# Check Hyprland environment
echo $HYPRLAND_INSTANCE_SIGNATURE

# Monitor window changes
hyprctl --batch "clients; activewindow"

# Test input method switching manually
busctl --user call org.fcitx.Fcitx5 /controller org.fcitx.Fcitx.Controller1 Activate         # Rime active
busctl --user call org.fcitx.Fcitx5 /rime org.fcitx.Fcitx.Rime1 SetSchema s rime_frost       # Chinese
busctl --user call org.fcitx.Fcitx5 /controller org.fcitx.Fcitx.Controller1 Deactivate       # English
fcitx5-remote                 # Get current state (1 = idle/English, 2 = active)
fcitx5-remote -n              # Get current input method name

# Test notifications
hyprctl notify 1 3000 "rgb(ff1ea3)" "Test notification"
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Hyprland community for the excellent window manager
- Fcitx5 and Rime developers for robust input method frameworks
- All contributors and users who help improve this project
