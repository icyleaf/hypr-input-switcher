package app

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"hypr-input-switcher/internal/config"
)

func TestReloadWhileIPCSocketIdle(t *testing.T) {
	dir, err := os.MkdirTemp("", "his-reload-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	runtime := filepath.Join(dir, "runtime")
	socketDir := filepath.Join(runtime, "hypr", "test")
	if err := os.MkdirAll(socketDir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test")
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	state := filepath.Join(dir, "engine")
	t.Setenv("FAKE_IBUS_ENGINE", state)
	write := func(path, content string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(state, "xkb:us::eng\n", 0600)
	write(filepath.Join(dir, "hyprctl"), "#!/bin/sh\nprintf '%s\\n' '{\"address\":\"0x1\",\"class\":\"app\",\"title\":\"app\"}'\n", 0700)
	write(filepath.Join(dir, "ibus"), "#!/bin/sh\nif [ \"$#\" = 1 ]; then cat \"$FAKE_IBUS_ENGINE\"; else printf '%s\\n' \"$2\" > \"$FAKE_IBUS_ENGINE\"; fi\n", 0700)
	cfgDir := filepath.Join(dir, "config")
	if err := os.Mkdir(cfgDir, 0700); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(cfgDir, "config.yaml")
	configText := func(method string) string {
		return fmt.Sprintf(`version: 3
description: Reload regression
backend: ibus
default_input_method: %s
input_methods:
  english:
    engine: "xkb:us::eng"
  chinese: rime
notifications:
  enabled: false
  icon_path: %s/icons
`, method, dir)
	}
	write(cfgPath, configText("english"), 0600)
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(socketDir, ".socket2.sock"), Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	app := NewApplication()
	manager, err := config.NewManager(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Load(); err != nil {
		t.Fatal(err)
	}
	app.configManager = manager
	manager.AddCallback(app.onConfigChanged)
	if err := manager.StartWatching(); err != nil {
		t.Fatal(err)
	}
	defer manager.StopWatching()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.runMonitoringLoop(ctx) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("monitor did not stop")
		}
	}()
	accept := func() *net.UnixConn {
		t.Helper()
		if err := listener.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		conn, err := listener.AcceptUnix()
		if err != nil {
			t.Fatal(err)
		}
		return conn
	}
	first := accept()
	defer first.Close()
	// Writing to a neighboring file must not restart the monitor.
	write(filepath.Join(cfgDir, "switcher.log"), "unrelated write", 0600)
	if err := listener.SetDeadline(time.Now().Add(600 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if unexpected, err := listener.AcceptUnix(); err == nil {
		unexpected.Close()
		t.Fatal("unrelated write restarted the monitor")
	} else if e, ok := err.(net.Error); !ok || !e.Timeout() {
		t.Fatal(err)
	}
	// Never send a compositor event. Changing the config must unblock the old
	// scanner and start a new session using the newly loaded default.
	write(cfgPath, configText("chinese"), 0600)
	second := accept()
	defer second.Close()
	data, err := os.ReadFile(state)
	if err != nil || string(data) != "rime\n" {
		t.Fatalf("new config not applied: %q, %v", data, err)
	}
	if err := first.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := first.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("old IPC connection not closed: %v", err)
	}
}
