package config

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

// nonInteractiveLayerNamespaces contains layer-shell namespaces known to be non-interactive
// overlays (such as notification daemons and OSD popups) that do not take keyboard focus.
// Configuring these in layer_rules causes input method hijacking and notification feedback loops.
var nonInteractiveLayerNamespaces = map[string]string{
	"omarchy-notifications":      "Omarchy notification daemon",
	"omarchy-osd":                "Omarchy on-screen display overlay",
	"mako":                       "Mako notification daemon",
	"dunst":                      "Dunst notification daemon",
	"swaync":                     "SwayNC notification center",
	"swaync-notification-window": "SwayNC notification window",
	"hyprland-notification":      "Hyprland notification overlay",
}

func LoadConfig(filePath string) (*Config, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, errors.New("configuration file does not exist")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	if err := validateConfig(&config); err != nil {
		return nil, err
	}

	config.Normalize()

	return &config, nil
}

// Normalize populates backward-compatible fields between input_methods and legacy maps
func (c *Config) Normalize() {
	if c.Fcitx5 == nil {
		c.Fcitx5 = &Fcitx5Config{
			Enabled:         c.Backend != "ibus",
			RimeInputMethod: "rime",
		}
	} else if c.Fcitx5.RimeInputMethod == "" {
		c.Fcitx5.RimeInputMethod = "rime"
	}
	if c.DisplayNames == nil {
		c.DisplayNames = make(map[string]string)
	}
	if c.Icons == nil {
		c.Icons = make(map[string]string)
	}
	if c.RimeSchemas == nil {
		c.RimeSchemas = make(map[string]string)
	}

	for label, im := range c.InputMethods {
		// Populate profile from legacy RimeSchemas if not specified
		if im.Profile == "" && c.RimeSchemas[label] != "" {
			im.Profile = c.RimeSchemas[label]
		}
		if im.Profile != "" && c.RimeSchemas[label] == "" {
			c.RimeSchemas[label] = im.Profile
		}

		// Sync DisplayName
		if im.DisplayName == "" && c.DisplayNames[label] != "" {
			im.DisplayName = c.DisplayNames[label]
		}
		if im.DisplayName != "" && c.DisplayNames[label] == "" {
			c.DisplayNames[label] = im.DisplayName
		}

		// Sync Icon
		if im.Icon == "" && c.Icons[label] != "" {
			im.Icon = c.Icons[label]
		}
		if im.Icon != "" && c.Icons[label] == "" {
			c.Icons[label] = im.Icon
		}

		c.InputMethods[label] = im
	}
}

func validateConfig(config *Config) error {
	switch config.Backend {
	case "", "fcitx5":
	case "ibus":
		if config.Version != CurrentConfigVersion {
			return fmt.Errorf("ibus backend requires configuration version %d", CurrentConfigVersion)
		}
		if config.Fcitx5 != nil && config.Fcitx5.Enabled {
			return errors.New("ibus backend cannot be combined with enabled fcitx5")
		}
		engines := make(map[string]string)
		for label, method := range config.InputMethods {
			if label == KeepInputMethod || label == "unknown" || label == "" || method.Engine == "" || method.Profile != "" || config.RimeSchemas[label] != "" {
				return fmt.Errorf("IBus input method %q requires an engine name without a profile (use the engine field for names containing colons)", label)
			}
			if previous, ok := engines[method.Engine]; ok {
				return fmt.Errorf("IBus input methods %q and %q share engine %q", previous, label, method.Engine)
			}
			engines[method.Engine] = label
		}
		checkTarget := func(target string) error {
			if _, ok := config.InputMethods[target]; !ok && target != KeepInputMethod {
				return fmt.Errorf("unknown IBus input method %q", target)
			}
			return nil
		}
		if err := checkTarget(config.DefaultInputMethod); err != nil {
			return err
		}
		for _, rule := range config.ClientRules {
			if err := checkTarget(rule.InputMethod); err != nil {
				return err
			}
		}
		for _, rule := range config.LayerRules {
			if err := checkTarget(rule.InputMethod); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unknown input method backend %q", config.Backend)
	}
	if config.Version <= 0 {
		return errors.New("invalid configuration version")
	}
	if config.Description == "" {
		return errors.New("description cannot be empty")
	}
	if len(config.InputMethods) == 0 {
		return errors.New("input methods cannot be empty")
	}
	if config.DefaultInputMethod == "" {
		return errors.New("default input method cannot be empty")
	}
	if config.Backend != "ibus" && len(config.ClientRules) == 0 && len(config.LayerRules) == 0 {
		return errors.New("at least one of client rules or layer rules must be defined")
	}
	for _, rule := range config.LayerRules {
		if desc, ok := nonInteractiveLayerNamespaces[rule.Namespace]; ok {
			return fmt.Errorf("layer rule namespace %q is a %s and does not take keyboard focus; configuring it in layer_rules causes input method hijacking and notification feedback loops", rule.Namespace, desc)
		}
	}
	return nil
}
