package recovery

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

type channel struct {
	net.Conn
	sent chan struct{}
}

func (c channel) CloseWrite() error {
	close(c.sent)

	return nil
}

func vncPipes(t *testing.T) (pipes, <-chan struct{}) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	remote, viewer := net.Pipe()
	local, server := net.Pipe()
	sent := make(chan struct{})
	pair := pipes{viewer, server, cancel, make(chan struct{})}
	t.Cleanup(func() { cancel(); _ = viewer.Close(); _ = server.Close(); pair.wait(t) })
	go func() { defer close(pair.done); relay(ctx, channel{remote, sent}, local) }()

	return pair, sent
}

func TestFinalResponse(t *testing.T) {
	pair, sent := vncPipes(t)
	send(t, direction{src: pair.local, dst: pair.remote})
	_ = pair.local.Close()

	select {
	case <-sent:
	case <-time.After(5 * time.Second):
		t.Fatal("送信終了を通知しませんでした")
	}

	select {
	case <-pair.done:
		t.Fatal("応答を読む前に切断されました")
	default:
	}

	_ = pair.remote.Close()
	pair.wait(t)
}

func TestVNCCancel(t *testing.T) {
	pair, _ := vncPipes(t)
	send(t, direction{src: pair.remote, dst: pair.local})
	pair.stop()
	pair.wait(t)

	if _, err := pair.local.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func TestVNCCancelDrain(t *testing.T) {
	pair, sent := vncPipes(t)
	_ = pair.local.Close()

	select {
	case <-sent:
	case <-time.After(5 * time.Second):
		t.Fatal("送信終了を通知しませんでした")
	}

	pair.stop()

	select {
	case <-pair.done:
	case <-time.After(time.Second):
		t.Fatal("取消後も応答の読み出しを待ち続けています")
	}
}
