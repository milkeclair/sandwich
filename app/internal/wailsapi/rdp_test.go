package wailsapi

import (
	"context"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func readyRDP(t *testing.T) (*Devices, authentication.Description) {
	t.Helper()

	viewer, req := pendingViewer(t)
	if err := viewer.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	return viewer, authentication.Description{Type: "offer", Local: req.Description.Remote, Remote: req.Description.Local, SDP: "v=0\r\na=sandwich-rdp\r\nm=application 9\r\n"}
}

func TestClaimRDP(t *testing.T) {
	viewer, offer := readyRDP(t)
	setup, key, err := viewer.claimOffer(t.Context(), offer, authentication.RDP)
	defer clear(key)

	if err != nil || setup.Purpose != authentication.RDP || setup.Self != authentication.Identity(key) {
		t.Fatal("今回の発信の端末鍵を引き継げません", err)
	}

	if _, _, err = viewer.claimOffer(t.Context(), offer, authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("同じ要求で再度応答できました", err)
	}
}

func TestStaleRDP(t *testing.T) {
	viewer, offer := readyRDP(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	if _, _, err := viewer.claimOffer(ctx, offer, authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("別の通信で照合結果が使えました", err)
	}
}

func TestRevokedRDP(t *testing.T) {
	viewer, offer := readyRDP(t)
	if err := viewer.profile.store.Revoke(t.Context(), viewer.connection.comparison.side.device); err != nil {
		t.Fatal(err)
	}

	if _, _, err := viewer.claimOffer(t.Context(), offer, authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("登録解除後に復旧を開始しました", err)
	}
}

func TestFirstRDP(t *testing.T) {
	viewer, offer := readyRDP(t)

	viewer.connection.comparison.consent.mutual = false
	if _, _, err := viewer.claimOffer(t.Context(), offer, authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("片側しか登録されていない接続を使いました", err)
	}
}

func TestUnsignedRDP(t *testing.T) {
	viewer, offer := readyRDP(t)
	if _, _, err := viewer.RecoveryAnswer(authentication.RDP)(t.Context(), offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("署名のない要求に応答しました", err)
	}
}
