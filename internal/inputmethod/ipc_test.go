package inputmethod

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestIdleIPCCancel(t *testing.T) {
	s, _ := testIBusSwitcher(t)
	c, p := net.Pipe()
	defer c.Close()
	defer p.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.handleEvents(ctx, c) }()
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("idle handler returned %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("idle IPC handler did not honor cancellation")
	}
}
