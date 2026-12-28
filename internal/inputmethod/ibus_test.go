package inputmethod

import (
	"os"
	"path/filepath"
	"testing"

	"hypr-input-switcher/internal/config"
)

func testIBusSwitcher(t *testing.T) (*Switcher, string) {
	t.Helper()
	dir := t.TempDir()
	state := filepath.Join(dir, "engine")
	t.Setenv("FAKE_IBUS_ENGINE", state)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	if err := os.WriteFile(filepath.Join(dir, "hyprctl"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	// Exercise the same CLI used by the backend; a successful but ignored
	// request models a service that didn't actually switch.
	script := `#!/bin/sh
[ "$1" = engine ] || exit 2
if [ "$#" = 1 ]; then cat "$FAKE_IBUS_ENGINE"; exit $?; fi
case "$2" in
  missing) exit 1 ;;
  ignored) exit 0 ;;
  *) printf '%s\n' "$2" > "$FAKE_IBUS_ENGINE" ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "ibus"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state, []byte("xkb:us::eng\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return NewSwitcher(&config.Config{
		Backend:            "ibus",
		DefaultInputMethod: "english",
		InputMethods: map[string]config.InputMethodConfig{
			"english":    {Engine: "xkb:us::eng"},
			"chinese":    {Engine: "rime"},
			"portuguese": {Engine: "typing-booster"},
			"missing":    {Engine: "missing"},
			"ignored":    {Engine: "ignored"},
		},
	}), state
}

func TestIBusPerAppMemory(t *testing.T) {
	s, _ := testIBusSwitcher(t)
	focus := func(class, address, want string) {
		t.Helper()
		if err := s.processWindowChange(&ClientInfo{Class: class, Address: address}); err != nil {
			t.Fatal(err)
		}
		if got := s.GetCurrent(); got != want {
			t.Fatalf("focus %s: got %s, want %s", class, got, want)
		}
	}
	toggle := func(engine string) {
		t.Helper()
		if _, err := ibusEngine(engine); err != nil {
			t.Fatal(err)
		}
	}
	focus("browser", "1", "english")
	toggle("rime")
	focus("editor", "2", "english")
	toggle("typing-booster")
	focus("terminal", "3", "english")
	focus("browser", "4", "chinese")
	focus("editor", "2", "portuguese")
	focus("terminal", "3", "english")
}

func TestIBusUnknownAndFailedSwitch(t *testing.T) {
	s, state := testIBusSwitcher(t)
	if err := os.WriteFile(state, []byte("unconfigured\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := s.GetCurrent(); got != "unknown" {
		t.Fatalf("unknown engine resolved to %s", got)
	}
	if err := s.processWindowChange(&ClientInfo{Class: "app"}); err != nil || s.GetCurrent() != "english" {
		t.Fatalf("configured default not restored from unknown engine: %v", err)
	}
	for _, label := range []string{"missing", "ignored", "not-configured"} {
		if err := s.Switch(label); err == nil {
			t.Fatalf("Switch(%q) unexpectedly succeeded", label)
		}
	}
	s.config.DefaultInputMethod = "ignored"
	if err := s.processWindowChange(&ClientInfo{Class: "different"}); err == nil {
		t.Fatal("expected failed transition")
	}
	if _, ok := s.appHistory["different"]; ok {
		t.Fatal("failed target was recorded as history")
	}
}

func TestIBusLayerDoesNotOverwriteAppMemory(t *testing.T) {
	s, _ := testIBusSwitcher(t)
	s.config.LayerRules = []config.LayerRule{{Namespace: "launcher", InputMethod: "english"}}
	if err := s.processWindowChange(&ClientInfo{Class: "browser", Address: "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ibusEngine("rime"); err != nil {
		t.Fatal(err)
	}
	// Fake hyprctl is intentionally unnecessary: layer events fall back to
	// the tracked window if no compositor is running.
	s.handleLayerEvent("launcher", true)
	if got := s.GetCurrent(); got != "english" {
		t.Fatalf("overlay got %s, want english", got)
	}
	s.handleLayerEvent("launcher", false)
	if got := s.GetCurrent(); got != "chinese" {
		t.Fatalf("restored engine got %s, want chinese", got)
	}
}

func TestFailedRestoreDoesNotOverwriteRememberedEngine(t *testing.T) {
	s, _ := testIBusSwitcher(t)
	s.appHistory["editor"] = "ignored"
	if err := s.processWindowChange(&ClientInfo{Class: "editor", Address: "0x1"}); err == nil {
		t.Fatal("expected failed restore")
	}
	s.handleLayerEvent("unconfigured", true)
	if err := s.processWindowChange(&ClientInfo{Class: "next", Address: "0x2"}); err != nil {
		t.Fatal(err)
	}
	if got := s.appHistory["editor"]; got != "ignored" {
		t.Fatalf("failed restore poisoned history: %q", got)
	}
}

func TestKeepLayerPreservesUserSelection(t *testing.T) {
	s, _ := testIBusSwitcher(t)
	s.config.LayerRules = []config.LayerRule{{Namespace: "launcher", InputMethod: config.KeepInputMethod}}
	if err := s.processWindowChange(&ClientInfo{Class: "browser", Address: "0x1"}); err != nil {
		t.Fatal(err)
	}
	s.handleLayerEvent("launcher", true)
	if _, err := ibusEngine("rime"); err != nil {
		t.Fatal(err)
	}
	s.handleLayerEvent("launcher", false)
	if got := s.GetCurrent(); got != "chinese" {
		t.Fatalf("keep layer changed current engine to %q", got)
	}
	if err := s.processWindowChange(&ClientInfo{Class: "editor", Address: "0x2"}); err != nil {
		t.Fatal(err)
	}
	if err := s.processWindowChange(&ClientInfo{Class: "browser", Address: "0x1"}); err != nil {
		t.Fatal(err)
	}
	if got := s.GetCurrent(); got != "chinese" {
		t.Fatalf("keep layer selection was not remembered: %q", got)
	}
}

func TestForcedLayerRestoresWindowWithKeepLayerOpen(t *testing.T) {
	s, _ := testIBusSwitcher(t)
	s.config.LayerRules = []config.LayerRule{
		{Namespace: "calculator", InputMethod: "english"},
		{Namespace: "clipboard", InputMethod: config.KeepInputMethod},
	}
	if err := s.processWindowChange(&ClientInfo{Class: "browser", Address: "0x1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ibusEngine("rime"); err != nil {
		t.Fatal(err)
	}
	s.handleLayerEvent("clipboard", true)
	s.handleLayerEvent("calculator", true)
	s.handleLayerEvent("calculator", true)
	if got := s.GetCurrent(); got != "english" {
		t.Fatalf("forced layer got %q", got)
	}
	s.handleLayerEvent("calculator", false)
	if got := s.GetCurrent(); got != "english" {
		t.Fatalf("remaining instance got %q", got)
	}
	s.handleLayerEvent("calculator", false)
	if got := s.GetCurrent(); got != "chinese" {
		t.Fatalf("forced layer did not restore window: %q", got)
	}
	if _, err := ibusEngine("typing-booster"); err != nil {
		t.Fatal(err)
	}
	s.handleLayerEvent("clipboard", false)
	if got := s.GetCurrent(); got != "portuguese" {
		t.Fatalf("keep layer did not preserve manual change: %q", got)
	}
}

func TestKeepLayerDoesNotBlockWindowFocusMemory(t *testing.T) {
	s, _ := testIBusSwitcher(t)
	s.config.LayerRules = []config.LayerRule{{Namespace: "clipboard", InputMethod: config.KeepInputMethod}}
	s.appHistory["editor"] = "chinese"
	if err := s.processWindowChange(&ClientInfo{Class: "browser", Address: "0x1"}); err != nil {
		t.Fatal(err)
	}
	s.handleLayerEvent("clipboard", true)
	if err := s.processWindowChange(&ClientInfo{Class: "editor", Address: "0x2"}); err != nil {
		t.Fatal(err)
	}
	if got := s.GetCurrent(); got != "chinese" {
		t.Fatalf("keep layer blocked editor's remembered engine: %q", got)
	}
	s.handleLayerEvent("clipboard", false)
	if got := s.GetCurrent(); got != "chinese" {
		t.Fatalf("closing keep layer reset engine: %q", got)
	}
}

func TestHyprlandFocusEventAddresses(t *testing.T) {
	s, state := testIBusSwitcher(t)
	path := filepath.Join(filepath.Dir(state), "active")
	t.Setenv("FAKE_ACTIVE_WINDOW", path)
	if err := os.WriteFile(filepath.Join(filepath.Dir(state), "hyprctl"), []byte("#!/bin/sh\ncat \"$FAKE_ACTIVE_WINDOW\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	setClient := func(json string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(json), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s.appHistory["browser"] = "chinese"
	s.appHistory["editor"] = "portuguese"
	setClient(`{"address":"0xabc","class":"browser","title":"browser"}`)
	if err := s.handleActiveWindowV2Event("abc"); err != nil {
		t.Fatal(err)
	}
	if s.currentClient.Class != "browser" || s.GetCurrent() != "chinese" {
		t.Fatal("bare v2 event ignored")
	}
	if _, err := ibusEngine("typing-booster"); err != nil {
		t.Fatal(err)
	}
	// A subsequent legacy/v2 pair for the same focus must not reset a manual selection.
	if err := s.handleActiveWindowEvent("browser,browser"); err != nil {
		t.Fatal(err)
	}
	if err := s.handleActiveWindowV2Event("abc"); err != nil {
		t.Fatal(err)
	}
	if s.GetCurrent() != "portuguese" {
		t.Fatal("duplicate event reset user selection")
	}
	setClient(`{"address":"0xdef","class":"editor","title":"editor"}`)
	// Stale events for a window already skipped must not change history.
	if err := s.handleActiveWindowV2Event("bad"); err != nil {
		t.Fatal(err)
	}
	if err := s.handleActiveWindowEvent("skipped,skipped"); err != nil {
		t.Fatal(err)
	}
	if s.currentClient.Class != "browser" {
		t.Fatal("stale event changed current client")
	}
	if err := s.handleActiveWindowV2Event("def"); err != nil {
		t.Fatal(err)
	}
	if s.currentClient.Class != "editor" || s.GetCurrent() != "portuguese" || s.appHistory["browser"] != "portuguese" {
		t.Fatal("latest focus or history incorrect")
	}
}
