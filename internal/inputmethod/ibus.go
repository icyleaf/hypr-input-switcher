package inputmethod

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"hypr-input-switcher/internal/config"
	"hypr-input-switcher/pkg/logger"
)

// IBus uses the supported CLI to access IBus's private bus. Unlike Fcitx5,
// English is an actual engine (e.g. xkb:us::eng), not a controller state.
type IBus struct {
	inputMethods map[string]config.InputMethodConfig
}

func NewIBus(inputMethods map[string]config.InputMethodConfig) *IBus {
	return &IBus{inputMethods: inputMethods}
}

func ibusEngine(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "ibus", append([]string{"engine"}, args...)...).Output()
	if err != nil {
		return "", fmt.Errorf("ibus engine: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func (i *IBus) IsAvailable() bool {
	_, err := ibusEngine()
	return err == nil
}

func (i *IBus) GetCurrent() string {
	engine, err := ibusEngine()
	if err != nil {
		logger.Debugf("Cannot query IBus engine: %v", err)
		return "unknown"
	}
	for label, method := range i.inputMethods {
		if method.Engine == engine {
			return label
		}
	}
	return "unknown"
}

func (i *IBus) Switch(target string) error {
	method, ok := i.inputMethods[target]
	if !ok {
		return fmt.Errorf("unknown IBus input method %q", target)
	}
	if _, err := ibusEngine(method.Engine); err != nil {
		return err
	}
	if observed := i.GetCurrent(); !verifySwitchReachedTarget(target, observed) {
		return fmt.Errorf("input method did not switch to %s (still %s)", target, observed)
	}
	return nil
}
