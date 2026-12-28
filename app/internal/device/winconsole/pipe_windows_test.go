//go:build windows && amd64

package winconsole

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestPipeClosure(t *testing.T) {
	listener, peer := testConsoleListener(t)

	client, err := DialConsolePipe(listener.Path(), peer)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = client.Close() })

	server, err := listener.Accept(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = server.Close() })

	checkPipeRoundtrip(t, localPipes{client: client, server: server})

	if err := peer.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := client.Write([]byte("no")); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("相手の監視を閉じた後も送信できた: %v", err)
	}

	var message [2]byte
	if _, err := server.Read(message[:]); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("相手の監視を閉じた後も読み取れた: %v", err)
	}
}

type localPipes struct{ client, server *ConsolePipe }

func checkPipeRoundtrip(t *testing.T, pair localPipes) {
	t.Helper()

	client, server := pair.client, pair.server

	if err := server.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}

	if _, err := client.Write([]byte("ok")); err != nil {
		t.Fatal(err)
	}

	var message [2]byte
	if _, err := io.ReadFull(server, message[:]); err != nil || string(message[:]) != "ok" {
		t.Fatalf("照合済みの相手と通信できなかった: %q, %v", message, err)
	}
}

func TestListenerCancel(t *testing.T) {
	listener, _ := testConsoleListener(t)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	if _, err := listener.Accept(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("相手が来ない場合に待ち受けを終了できなかった: %v", err)
	}

	if _, err := listener.Accept(t.Context()); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("終了済みの待受ハンドルを再使用した: %v", err)
	}
}

func testConsoleListener(t *testing.T) (*ConsoleListener, *ConsolePeer) {
	t.Helper()

	if !windows.GetCurrentProcessToken().IsElevated() || !OnDefaultDesktop() {
		t.Skip("管理者の通常デスクトップが必要")
	}

	peer, err := PinConsolePeer(windows.CurrentProcess())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = peer.Close() })

	listener, err := ListenConsoleAt(NewConsolePath(), peer)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	return listener, peer
}
