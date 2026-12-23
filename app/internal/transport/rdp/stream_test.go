//go:build freerdp && cgo

package rdp

import (
	"context"
	"errors"
	"io"
	"net"
	"runtime/cgo"
	"testing"
	"time"
)

const limit = 3 * time.Second

func newClient(t *testing.T) *Client {
	t.Helper()

	client, err := New("pc.example")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(client.Close)

	return client
}

func TestCancelWait(t *testing.T) {
	client := newClient(t)
	local, peer := net.Pipe()
	defer func() { _ = peer.Close() }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	received := make(chan error, 1)
	go func() {
		defer cancel()

		if err := peer.SetReadDeadline(time.Now().Add(limit)); err != nil {
			received <- err

			return
		}

		var buf [4096]byte
		_, err := peer.Read(buf[:])
		received <- err
	}()
	err := client.Connect(ctx, local)

	if readErr := <-received; readErr != nil {
		t.Fatal(readErr)
	}

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("中止後の結果 %v", err)
	}
}

func TestPeerClosed(t *testing.T) {
	client := newClient(t)
	local, peer := net.Pipe()
	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()
	go func() {
		defer func() { _ = peer.Close() }()
		_, _ = io.CopyN(io.Discard, peer, 1)
	}()

	if err := client.Connect(ctx, local); !errors.Is(err, ErrStream) {
		t.Fatalf("切断時の結果 %v", err)
	}
}

func TestCancelledStart(t *testing.T) {
	client := newClient(t)
	local, peer := net.Pipe()
	defer func() { _ = peer.Close() }()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := client.Connect(ctx, local); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	if _, err := peer.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("中止済みの接続で通信 %v", err)
	}
}

func TestUsedClient(t *testing.T) {
	client := newClient(t)
	first, peer := net.Pipe()
	_ = peer.Close()
	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()

	if err := client.Connect(ctx, first); !errors.Is(err, ErrStream) {
		t.Fatal(err)
	}

	next, other := net.Pipe()
	defer func() { _ = other.Close() }()

	if err := client.Connect(ctx, next); !errors.Is(err, ErrStream) {
		t.Fatalf("終了済みの接続を再利用 %v", err)
	}
}

func TestWaitingDeadline(t *testing.T) {
	client := newClient(t)
	local, peer := net.Pipe()
	defer func() { _ = peer.Close() }()
	const wait = 250 * time.Millisecond
	ctx, cancel := context.WithTimeout(t.Context(), wait)
	defer cancel()
	go func() { _, _ = io.Copy(io.Discard, peer) }()

	if err := client.Connect(ctx, local); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("応答待ちの中断 %v", err)
	}
}

func TestWriteDeadline(t *testing.T) {
	client := newClient(t)
	local, peer := net.Pipe()
	defer func() { _ = peer.Close() }()
	const wait = 100 * time.Millisecond
	ctx, cancel := context.WithTimeout(t.Context(), wait)
	defer cancel()

	if err := client.Connect(ctx, local); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("送信待ちの中断 %v", err)
	}
}

func TestWrongHandle(t *testing.T) {
	handle := cgo.NewHandle("not a stream")
	defer handle.Delete()

	if streamFor(handle) != nil {
		t.Fatal("通信以外のハンドルを受け付けました")
	}
}
