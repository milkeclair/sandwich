package wailsapi

import (
	"context"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func readyVNC(t *testing.T) (*Devices, authentication.Description) {
	t.Helper()
	viewer, offer := readyRDP(t)
	offer.SDP = "v=0\r\na=sandwich-vnc\r\nm=application 9\r\n"

	return viewer, offer
}

func TestVNCClaim(t *testing.T) {
	viewer, offer := readyVNC(t)
	setup, key, err := viewer.claimOffer(t.Context(), offer, authentication.VNC)
	defer clear(key)

	if err != nil || setup.Purpose != authentication.VNC || setup.Self != authentication.Identity(key) {
		t.Fatal("VNCの発信を照合できません", err)
	}
}

func TestVNCRepeat(t *testing.T) {
	viewer, offer := readyVNC(t)
	_, key, err := viewer.claimOffer(t.Context(), offer, authentication.VNC)
	defer clear(key)

	if err != nil {
		t.Fatal(err)
	}

	offer.SDP = "v=0\r\na=sandwich-rdp\r\nm=application 9\r\n"
	if _, _, err = viewer.claimOffer(t.Context(), offer, authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("RDPで発信を再利用できました")
	}
}

func TestVNCWrongOffer(t *testing.T) {
	viewer, offer := readyRDP(t)
	if _, _, err := viewer.claimOffer(t.Context(), offer, authentication.VNC); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("RDPの要求をVNCに渡しました")
	}
}

func TestVNCUnsigned(t *testing.T) {
	viewer, offer := readyVNC(t)
	if _, _, err := viewer.RecoveryAnswer(authentication.VNC)(t.Context(), offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("署名なしで応答しました", err)
	}
}

func TestVNCRevoked(t *testing.T) {
	viewer, offer := readyVNC(t)
	if err := viewer.profile.store.Revoke(t.Context(), viewer.connection.comparison.side.device); err != nil {
		t.Fatal(err)
	}

	if _, _, err := viewer.claimOffer(t.Context(), offer, authentication.VNC); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("登録解除後に発信できました")
	}
}

func TestVNCApproval(t *testing.T) {
	host, req := checkedHost(t)
	setup, key, err := host.claimIncoming(t.Context(), sampleNonce, authentication.VNC)
	defer clear(key)

	if err != nil || setup.Purpose != authentication.VNC {
		t.Fatal(err)
	}

	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(t.Context(), setup.Target); err != nil || ok {
		t.Fatal("自動許可を取り消した端末から復旧できました", err)
	}
}

func TestVNCReused(t *testing.T) {
	host, _ := checkedHost(t)
	_, key, err := host.claimIncoming(t.Context(), sampleNonce, authentication.RDP)
	defer clear(key)

	if err != nil {
		t.Fatal(err)
	}

	if _, _, err = host.OfferVNC(t.Context(), sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("VNCで着信を再利用できました", err)
	}
}

func TestVNCMissingConnection(t *testing.T) {
	viewer, offer := readyVNC(t)

	viewer.connection.comparison.side.done = nil
	if _, _, err := viewer.claimOffer(context.Background(), offer, authentication.VNC); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("接続を識別できない状態で承認しました")
	}
}
