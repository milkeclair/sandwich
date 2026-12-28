//go:build linux && !android

package wayvnc

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestAbandonedStreamClosesControl(t *testing.T) {
	greeter, receiver := responsePair(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	bridge := Greeter{Conn: receiver}

	conn, err := bridge.RequestStream(ctx, func(context.Context) (*net.UnixConn, error) {
		return nil, context.DeadlineExceeded
	})
	if conn != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("画面の着信期限切れを返していません", err)
	}

	if err := greeter.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}

	request, err := io.ReadAll(greeter)
	if err != nil || len(request) != 1 || request[0] != streamRequest {
		t.Fatal("期限切れの受付を閉じていません", request, err)
	}
}

func TestRelayStreamClosesBothSockets(t *testing.T) {
	viewer, stream := responsePair(t)
	local, screen := responsePair(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	setRelayDeadlines(t, relayWait{timeout: 2 * time.Second, sockets: []*net.UnixConn{viewer, screen}})

	done := make(chan struct{})
	go func() {
		defer close(done)
		relayStream(ctx, stream, local)
	}()

	assertForward(t, relayCheck{from: screen, destination: viewer, value: "screen"})
	assertForward(t, relayCheck{from: viewer, destination: screen, value: "input"})
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("中継が終了しません")
	}

	for _, conn := range []*net.UnixConn{viewer, screen} {
		assertRelayEOF(t, relayEOF{conn: conn, message: "中継を終了した後も接続が残っています"})
	}
}

type relayCheck struct {
	from, destination net.Conn
	value             string
}

func assertForward(t *testing.T, check relayCheck) {
	from, destination, value := check.from, check.destination, check.value
	t.Helper()

	if _, err := io.WriteString(from, value); err != nil {
		t.Fatal(err)
	}

	actual := make([]byte, len(value))
	if _, err := io.ReadFull(destination, actual); err != nil || string(actual) != value {
		t.Fatal("画面への入出力が中継されませんでした", actual, err)
	}
}

func TestRelayStreamDeliversReplyAfterViewerHalfClose(t *testing.T) {
	viewer, stream := responsePair(t)
	local, screen := responsePair(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	setRelayDeadlines(t, relayWait{timeout: time.Second, sockets: []*net.UnixConn{viewer, screen}})

	done := make(chan struct{})
	go func() {
		defer close(done)
		relayStream(ctx, stream, local)
	}()

	assertForward(t, relayCheck{from: viewer, destination: screen, value: "input"})

	if err := viewer.CloseWrite(); err != nil {
		t.Fatal(err)
	}

	assertRelayEOF(t, relayEOF{conn: screen, message: "映像側に入力の終端が届きませんでした"})

	assertForward(t, relayCheck{from: screen, destination: viewer, value: "reply"})

	if err := screen.CloseWrite(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("双方の書き込み終了後に中継が残りました")
	}
}

type relayEOF struct {
	conn    net.Conn
	message string
}

func assertRelayEOF(t *testing.T, check relayEOF) {
	conn, message := check.conn, check.message
	t.Helper()

	var next [1]byte
	if _, err := conn.Read(next[:]); !errors.Is(err, io.EOF) {
		t.Fatal(message, err)
	}
}

type relayWait struct {
	timeout time.Duration
	sockets []*net.UnixConn
}

func setRelayDeadlines(t *testing.T, wait relayWait) {
	timeout, sockets := wait.timeout, wait.sockets
	t.Helper()

	for _, conn := range sockets {
		if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
			t.Fatal(err)
		}
	}
}
