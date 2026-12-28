package consoleagent

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/signinagent"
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

func TestVerifyConsentShare(t *testing.T) {
	const approved = "12345678-1234-1234-1234-123456789012"
	for _, test := range []struct {
		name      string
		requested string
		want      error
	}{
		{name: "approved", requested: approved},
		{name: "different share", requested: "12345678-1234-1234-1234-123456789013", want: os.ErrPermission},
	} {
		t.Run(test.name, func(t *testing.T) {
			var request bytes.Buffer
			if err := signinagent.WriteConsentRequest(&request, test.requested); err != nil {
				t.Fatal(err)
			}

			if err := verifyConsentShare(&request, approved); !errors.Is(err, test.want) {
				t.Fatalf("共有IDの照合結果: got %v, want %v", err, test.want)
			}
		})
	}
}
