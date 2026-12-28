//go:build windows && amd64 && cgo && integration

package host

import (
	"encoding/json"
	"image"
	"net"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func (cycle consentCycle) sendCommands(t *testing.T, commands []command) {
	t.Helper()

	ctx, link := cycle.ctx, cycle.link

	for _, cmd := range commands {
		raw, err := json.Marshal(cmd)
		if err != nil {
			t.Fatal(err)
		}

		if err := link.remote.SendText(string(raw)); err != nil {
			t.Fatal(err)
		}
	}

	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()

	for len(link.inbox) < len(commands) {
		select {
		case <-ctx.Done():
			t.Fatal("timed out waiting for WebRTC commands")
		case <-ticker.C:
		}
	}
}

func writeConsentFrame(t *testing.T, worker net.Conn) {
	t.Helper()

	const timeout = 4 * time.Second
	if err := worker.SetDeadline(time.Now().Add(timeout)); err != nil {
		t.Fatal(err)
	}

	frame := consentFrame(t, capture.Display{Bounds: image.Rect(-8, 8, 0, 16)})
	if _, err := frame.WriteTo(worker); err != nil {
		t.Fatal(err)
	}
}
