package peer

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func vncPair(t *testing.T) (VNCConn, VNCConn) {
	t.Helper()
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.VNC, authentication.VNC
	first, second := exchange(t, host, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	sender, err := first.OpenVNC(ctx)
	if err != nil {
		t.Fatal(err)
	}

	receiver, err := second.OpenVNC(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return sender, receiver
}

func TestVNCWrongPurpose(t *testing.T) {
	host, viewer := devices(t)

	first, _ := exchange(t, host, viewer)
	if _, err := first.OpenVNC(t.Context()); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestVNCRevoked(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.VNC, authentication.VNC

	first, _ := exchange(t, host, viewer)
	if err := host.store.Revoke(t.Context(), host.setup.Target); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if _, err := first.OpenVNC(ctx); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestVNCDeadline(t *testing.T) {
	sender, receiver := vncPair(t)
	timer := time.AfterFunc(waitLimit, func() { _ = receiver.Close() })
	defer timer.Stop()

	if err := receiver.SetDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}

	buf := make([]byte, 1)
	if _, err := receiver.Read(buf); err == nil {
		t.Fatal("通信期限を過ぎました")
	}

	if err := receiver.SetDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}

	if _, err := sender.Write([]byte{7}); err != nil {
		t.Fatal(err)
	}

	if _, err := io.ReadFull(receiver, buf); err != nil || buf[0] != 7 {
		t.Fatal("期限解除後に再開できません", err)
	}
}

func TestVNCClose(t *testing.T) {
	_, receiver := vncPair(t)
	done := make(chan error, 1)
	go func() { _, err := receiver.Read(make([]byte, 1)); done <- err }()

	if err := receiver.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("切断後に読み出せました")
		}
	case <-time.After(waitLimit):
		t.Fatal("切断後に受信が停止しません")
	}
}

func TestVNCFinalResponse(t *testing.T) {
	sender, receiver := vncPair(t)
	if err := receiver.SetReadDeadline(time.Now().Add(waitLimit)); err != nil {
		t.Fatal(err)
	}

	const message = "last"
	if _, err := io.WriteString(sender, message); err != nil {
		t.Fatal(err)
	}

	if err := sender.CloseWrite(); err != nil {
		t.Fatal(err)
	}

	payload, err := io.ReadAll(receiver)
	if err != nil || string(payload) != message {
		t.Fatal("終了前の応答が届きません", err)
	}
}

func TestVNCName(t *testing.T) {
	sender, receiver := vncPair(t)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if err := sender.SendName(ctx, "display.test"); err != nil {
		t.Fatal(err)
	}

	if _, err := io.WriteString(sender, "RFB"); err != nil {
		t.Fatal(err)
	}

	name, err := receiver.ReadName(ctx)
	if err != nil || name != "display.test" {
		t.Fatal(name, err)
	}

	if err := receiver.SetReadDeadline(time.Now().Add(waitLimit)); err != nil {
		t.Fatal(err)
	}

	var payload [3]byte
	if _, err := io.ReadFull(receiver, payload[:]); err != nil || string(payload[:]) != "RFB" {
		t.Fatal(payload, err)
	}
}

func TestVNCNamePort(t *testing.T) {
	sender, _ := vncPair(t)
	if !errors.Is(sender.SendName(t.Context(), "display.test:5900"), ErrName) {
		t.Fatal("ポートを含む照合名を送りました")
	}
}

func TestVNCNameCanceled(t *testing.T) {
	_, receiver := vncPair(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := receiver.ReadName(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestVNCTarget(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.VNC, authentication.VNC
	_, link := exchange(t, host, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if _, err := link.OpenVNC(ctx); err != nil {
		t.Fatal(err)
	}

	link.Close()

	if target, ok := link.VNCTarget(viewer.setup.Local); !ok || target != host.setup.Self {
		t.Fatal("照合済みの接続先を引き継げません")
	}

	if _, ok := link.VNCTarget(host.setup.Local); ok {
		t.Fatal("別の接続に引き継ぎました")
	}
}
