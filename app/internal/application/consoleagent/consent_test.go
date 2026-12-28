package consoleagent

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestConsentLifetime(t *testing.T) {
	const share = "12345678-1234-1234-1234-123456789012"
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	relay := &testRelay{closed: make(chan struct{})}
	consent := BindShareConsent(ctx, share, relay)
	defer consent.Close()

	if _, err := consent.Open(); !errors.Is(err, io.EOF) || relay.share != share {
		t.Fatalf("承認した共有IDを渡せなかった: %q, %v", relay.share, err)
	}

	cancel()

	select {
	case <-relay.closed:
	case <-time.After(time.Second):
		t.Fatal("共有終了後もUAC中継が開いている")
	}

	if _, err := consent.Open(); !errors.Is(err, context.Canceled) {
		t.Fatalf("終了した共有でUAC中継を開始できた: %v", err)
	}
}

type testRelay struct {
	closed chan struct{}
	share  string
}

func (relay *testRelay) Close() error {
	close(relay.closed)

	return nil
}

func (relay *testRelay) Open(_ context.Context, share string) (io.ReadWriteCloser, error) {
	relay.share = share

	return nil, io.EOF
}
