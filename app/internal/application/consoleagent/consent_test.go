package consoleagent

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestShareConsentUsesOriginalShareAndClosesOnCancellation(t *testing.T) {
	const share = "12345678-1234-1234-1234-123456789012"
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	relay := &shareConsentTestRelay{closed: make(chan struct{})}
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

type shareConsentTestRelay struct {
	closed chan struct{}
	share  string
}

func (relay *shareConsentTestRelay) Close() error {
	close(relay.closed)

	return nil
}

func (relay *shareConsentTestRelay) Open(_ context.Context, share string) (io.ReadWriteCloser, error) {
	relay.share = share

	return nil, io.EOF
}

func TestConsoleRoundMatchesOriginalShare(t *testing.T) {
	const approved = "12345678-1234-1234-1234-123456789012"
	for _, test := range []struct {
		name      string
		requested string
		accepted  bool
	}{
		{name: "approved", requested: approved, accepted: true},
		{name: "different share", requested: "12345678-1234-1234-1234-123456789013", accepted: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var request bytes.Buffer
			if err := writeConsoleRound(&request, consentMode, test.requested, uuid.New()); err != nil {
				t.Fatal(err)
			}

			mode, path, err := readConsoleRound(&request, approved)
			if (err == nil) != test.accepted || test.accepted && (mode != consentMode || path == "") {
				t.Fatalf("共有IDの照合結果: mode=%v, err=%v", mode, err)
			}
		})
	}
}

func TestConsoleRoundReusesBindingWithSeparatePipeNames(t *testing.T) {
	const share = "12345678-1234-1234-1234-123456789012"
	var request bytes.Buffer
	first := uuid.New()
	second := uuid.New()

	if err := writeConsoleRound(&request, administrativeMode, share, first); err != nil {
		t.Fatal(err)
	}

	if err := writeConsoleRound(&request, consentMode, share, second); err != nil {
		t.Fatal(err)
	}

	mode, firstPath, err := readConsoleRound(&request, share)
	if err != nil || mode != administrativeMode || firstPath == "" {
		t.Fatalf("通常デスクトップの中継を開けない: %v, %v", mode, err)
	}

	mode, secondPath, err := readConsoleRound(&request, share)
	if err != nil || mode != consentMode || secondPath == firstPath || request.Len() != 0 {
		t.Fatalf("同じ承認で別のUAC中継を開けない: %v, %v", mode, err)
	}
}
