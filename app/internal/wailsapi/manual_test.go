package wailsapi

import (
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestMissingConsent(t *testing.T) {
	host, req := pendingHost(t, false)
	if host.StartHost(req.Exchange.Local) {
		t.Fatal("手動許可を待たずに開始できた")
	}
}

func consent(t *testing.T, host *Devices, req request) bool {
	t.Helper()
	req.Action = "consent"

	var reply result
	if err := host.dispatch(t.Context(), req, &reply, true); err != nil {
		t.Fatal(err)
	}

	return reply.Ready
}

func TestHostFirst(t *testing.T) {
	host, req := beforeCheck(t, false)
	if consent(t, host, req) {
		t.Fatal("相手の確認前に開始できた")
	}

	var reply result
	if err := host.dispatch(t.Context(), req, &reply, true); err != nil || !reply.Ready {
		t.Fatalf("相手の確認後に開始できない err=%v", err)
	}
}

func TestViewerFirst(t *testing.T) {
	host, req := pendingHost(t, false)
	if !consent(t, host, req) {
		t.Fatal("手動許可後に開始できない")
	}
}

func TestStaleConsent(t *testing.T) {
	host, req := pendingHost(t, false)
	req.Action = "consent"

	req.Exchange.Local = "12345678-1234-4234-8234-123456789099"
	if err := host.dispatch(t.Context(), req, &result{}, true); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("古い要求の許可を受理した err=%v", err)
	}
}

func TestRepeatedConsent(t *testing.T) {
	host, req := pendingHost(t, false)
	consent(t, host, req)

	req.Action = "consent"
	if err := host.dispatch(t.Context(), req, &result{}, true); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("重複した許可を受理した err=%v", err)
	}
}

func TestConsentAlone(t *testing.T) {
	host, req := beforeCheck(t, false)
	consent(t, host, req)

	if host.StartHost(req.Exchange.Local) {
		t.Fatal("本人の許可だけで開始できた")
	}
}

func TestCancelledConsent(t *testing.T) {
	host, req := pendingHost(t, false)

	req.Action = "discard"
	if err := host.dispatch(t.Context(), req, &result{}, true); err != nil {
		t.Fatal(err)
	}

	req.Action = "consent"
	if err := host.dispatch(t.Context(), req, &result{}, true); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("取り消し後の許可を受理した err=%v", err)
	}
}

func TestAutomaticReady(t *testing.T) {
	host, req := beforeCheck(t, true)

	var reply result
	if err := host.dispatch(t.Context(), req, &reply, true); err != nil || !reply.Ready {
		t.Fatalf("相手の確認後に自動許可されなかった err=%v", err)
	}
}
