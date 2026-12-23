package recovery

import (
	"context"
	"crypto/ed25519"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

func TestUnsigned(t *testing.T) {
	first, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	second, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	target := pairing.FromKey(second)
	target.Binding = strings.Repeat("a", 64)

	link, err := peer.NewLink(t.Context(), peer.Recovery{
		Purpose: authentication.RDP, Origin: "https://example.org/", Self: pairing.FromKey(first), Target: target,
		Local: strings.Repeat("a", 36), Remote: strings.Repeat("b", 36),
		Allowed: func(context.Context, pairing.Device) (bool, error) { return true, nil },
	})
	if err != nil {
		t.Fatal(err)
	}

	err = ServeRDP(t.Context(), link, func(context.Context) (net.Conn, string, error) {
		t.Fatal("応答署名の検証前に接続しました")

		return nil, "", io.EOF
	})
	if !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

type pipes struct {
	remote, local net.Conn
	stop          context.CancelFunc
	done          chan struct{}
}

func connect(t *testing.T) pipes {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	remote, viewer := net.Pipe()
	local, server := net.Pipe()
	pair := pipes{viewer, server, cancel, make(chan struct{})}
	t.Cleanup(func() {
		cancel()
		_ = viewer.Close()
		_ = server.Close()
		pair.wait(t)
	})

	deadline := time.Now().Add(5 * time.Second)
	if err := viewer.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}

	if err := server.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}

	go func() {
		defer close(pair.done)
		transfer(ctx, remote, local)
	}()

	return pair
}

func (p pipes) wait(t *testing.T) {
	t.Helper()

	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
		t.Fatal("通信の終了を確認できません")
	}
}

type direction struct{ src, dst net.Conn }

func send(t *testing.T, path direction) {
	t.Helper()
	payload := strings.Repeat("test", 18000)
	result := make(chan error, 1)
	go func() { _, err := io.WriteString(path.src, payload); result <- err }()

	received := make([]byte, len(payload))
	if _, err := io.ReadFull(path.dst, received); err != nil {
		t.Fatal(err)
	}

	if err := <-result; err != nil || string(received) != payload {
		t.Fatal("受信内容が一致しません", err)
	}
}

func TestToWindows(t *testing.T) {
	p := connect(t)
	send(t, direction{src: p.remote, dst: p.local})
}

func TestFromWindows(t *testing.T) {
	p := connect(t)
	send(t, direction{src: p.local, dst: p.remote})
}

func TestViewerClosed(t *testing.T) {
	p := connect(t)
	_ = p.remote.Close()
	p.wait(t)

	if _, err := p.local.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func TestWindowsClosed(t *testing.T) {
	p := connect(t)
	_ = p.local.Close()
	p.wait(t)

	if _, err := p.remote.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func TestRevoked(t *testing.T) {
	p := connect(t)
	p.stop()
	p.wait(t)

	if _, err := p.local.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}
