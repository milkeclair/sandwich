package recovery

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestLocalEnd(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()

	local, server := localScreen(t, ctx)
	remote, viewer := net.Pipe()
	defer func() { _ = viewer.Close() }()
	sent := make(chan struct{})
	done := make(chan struct{})
	go func() { defer close(done); relay(ctx, channel{remote, sent}, local) }()
	send(t, direction{src: server, dst: viewer})

	if err := local.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-sent:
	case <-done:
		t.Fatal("ローカル画面の終了が操作側に届く前に通信を打ち切りました")
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestRevokedEnd(t *testing.T) {
	pair, sent := vncPipes(t)
	send(t, direction{src: pair.local, dst: pair.remote})
	pair.stop()
	pair.wait(t)

	select {
	case <-sent:
		t.Fatal("明示的な取り消しを画面の終了として通知しました")
	default:
	}
}

func localScreen(t *testing.T, ctx context.Context) (net.Conn, net.Conn) {
	t.Helper()

	socket, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = socket.Close() }()

	server, err := (&net.Dialer{}).DialContext(ctx, "tcp4", socket.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = server.Close() })

	local, err := socket.Accept()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = local.Close() })

	return local, server
}
