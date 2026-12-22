package wailsapi

import (
	"context"
	"testing"
)

func TestViewerRegistration(t *testing.T) {
	host, msg := signedAnswer(t.Context(), t)

	device := host.connection.comparison.side.device
	if err := host.profile.store.Revoke(t.Context(), device); err != nil {
		t.Fatal(err)
	}

	if _, _, err := host.Inspect(t.Context(), sampleNonce, msg); err != nil {
		t.Fatal(err)
	}

	if err := host.RegisterViewer(t.Context(), sampleNonce); err != nil {
		t.Fatal(err)
	}

	if known, err := host.profile.store.Known(t.Context(), device); err != nil || !known {
		t.Fatal("初回の接続相手を登録できない", err)
	}
}

func TestUnverifiedViewer(t *testing.T) {
	host, _ := signedAnswer(t.Context(), t)
	if host.RegisterViewer(t.Context(), sampleNonce) == nil {
		t.Fatal("署名の確認前に登録された")
	}
}

func TestOtherViewer(t *testing.T) {
	host, req := connectedHost(t)
	if host.RegisterViewer(t.Context(), viewerNonce) == nil {
		t.Fatalf("別の接続で登録できた %s", req.Exchange.Local)
	}
}

func TestCancelledViewer(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	host, msg := signedAnswer(ctx, t)
	if _, _, err := host.Inspect(ctx, sampleNonce, msg); err != nil {
		t.Fatal(err)
	}

	cancel()

	if host.RegisterViewer(t.Context(), sampleNonce) == nil {
		t.Fatal("取り消した接続相手を登録した")
	}
}

func TestRemovedViewer(t *testing.T) {
	host, req := connectedHost(t)
	if err := host.profile.store.Revoke(t.Context(), req.Device); err != nil {
		t.Fatal(err)
	}

	if host.RegisterViewer(t.Context(), req.Exchange.Local) == nil {
		t.Fatal("解除後に同じ接続で再登録した")
	}

	if known, err := host.profile.store.Known(t.Context(), req.Device); err != nil || known {
		t.Fatal("解除した登録が復活した", err)
	}
}

func TestAutomaticViewer(t *testing.T) {
	host, req := connectedHost(t)
	if automatic, err := host.profile.store.Automatic(t.Context(), req.Device); err != nil || !automatic {
		t.Fatal("自動許可が解除された", err)
	}
}

func TestWindowRegistration(t *testing.T) {
	host, req := connectedHost(t)

	req.Action = "register"
	if host.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}) == nil {
		t.Fatal("受信画面が登録を代行した")
	}
}
