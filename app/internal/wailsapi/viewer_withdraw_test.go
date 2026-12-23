package wailsapi

import (
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func pendingViewer(t *testing.T) (*Devices, request) {
	t.Helper()

	const local = "12345678-1234-4234-8234-123456789012"
	const remote = "12345678-1234-4234-8234-123456789013"
	viewer, key := registeredHost(t.Context(), hostSetup{test: t, automatic: false})
	host := authentication.Identity(key)
	host.Binding = testBinding
	self := authentication.Identity(viewer.profile.key)
	self.Binding = testBinding
	req := request{Action: "invite", Challenge: host.ID, Exchange: exchange{Local: local}}

	var invite result
	if err := viewer.dispatch(t.Context(), operation{req: req, reply: &invite, busy: true}); err != nil {
		t.Fatal(err)
	}

	_, proof, err := authentication.Accept(authentication.Acceptance{Origin: "https://example.org/", Host: key, Viewer: self, Local: remote, Remote: local, Commit: invite.Commitment, Known: true})
	if err != nil {
		t.Fatal(err)
	}

	req.Device = host

	viewer.verifyViewer(t, signaling.Verification{Local: local, Owner: signaling.Owner{Device: host, Nonce: remote}, Proof: proof, Resume: true})

	req.Description = signedOffer(t, offerSetup{sender: authentication.Sender{Purpose: authentication.Desktop, Origin: "https://example.org/", Key: key, Peer: self}, offer: authentication.Description{Type: "offer", Local: remote, Remote: local, SDP: "v=0"}})
	req.Action = "matched"

	return viewer, req
}

func TestWithdrawBeforeMatch(t *testing.T) {
	viewer, req := pendingViewer(t)
	if err := viewer.profile.store.Revoke(t.Context(), req.Device); err != nil {
		t.Fatal(err)
	}

	if err := viewer.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("登録解除後の照合結果 %v", err)
	}
}

func TestWithdrawBeforeDisplay(t *testing.T) {
	viewer, req := pendingViewer(t)

	ctx := t.Context()
	if err := viewer.dispatch(ctx, operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	req.Action = "verify"
	if err := viewer.dispatch(ctx, operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	if err := viewer.profile.store.Revoke(ctx, req.Device); err != nil {
		t.Fatal(err)
	}

	req.Action = "register"

	err := viewer.dispatch(ctx, operation{req: req, reply: &result{}, busy: true})
	if !errors.Is(err, pairing.ErrKey) {
		t.Errorf("登録解除後の接続結果 %v", err)
	}

	known, err := viewer.profile.store.Known(ctx, req.Device)
	if err != nil || known {
		t.Fatalf("解除した端末の登録状態 %t %v", known, err)
	}
}

func (viewer *Devices) verifyViewer(t *testing.T, verification signaling.Verification) {
	t.Helper()

	_, revealed, err := viewer.Reveal(t.Context(), verification)
	if err != nil {
		t.Fatal(err)
	}

	if revealed.Compare || !revealed.Known {
		t.Fatal("登録済み端末の照合が必要になりました")
	}
}

type offerSetup struct {
	sender authentication.Sender
	offer  authentication.Description
}

func signedOffer(t *testing.T, setup offerSetup) authentication.Description {
	t.Helper()
	offer := setup.offer

	signature, err := offer.Seal(setup.sender)
	if err != nil {
		t.Fatal(err)
	}

	offer.Signature = signature
	offer.Local, offer.Remote = offer.Remote, offer.Local

	return offer
}
