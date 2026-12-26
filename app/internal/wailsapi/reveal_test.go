package wailsapi

import (
	"context"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

type inviteFixture struct {
	viewer *Devices
	owner  signaling.Owner
	reply  *authentication.Reply
	proof  authentication.Proof
}

func invitation(t *testing.T) inviteFixture {
	t.Helper()
	const known = true

	return ownerInvitation(t, known)
}

func ownerInvitation(t *testing.T, known bool) inviteFixture {
	t.Helper()
	viewer, key := registeredHost(t.Context(), hostSetup{test: t, automatic: false})
	host := authentication.Identity(key)
	host.Binding = testBinding
	owner := signaling.Owner{Device: host, Nonce: "12345678-1234-4234-8234-123456789013"}
	req := request{Action: "invite", Challenge: host.ID, Exchange: exchange{Local: sampleNonce}}

	var invite result
	if err := viewer.dispatch(t.Context(), operation{req: req, reply: &invite, busy: true}); err != nil {
		t.Fatal(err)
	}

	self := authentication.Identity(viewer.profile.key)
	self.Binding = testBinding

	reply, proof, err := authentication.Accept(authentication.Acceptance{Origin: viewer.profile.origin, Host: key, Viewer: self, Local: owner.Nonce, Remote: sampleNonce, Commit: invite.Commitment, Known: known})
	if err != nil {
		t.Fatal(err)
	}

	return inviteFixture{viewer: viewer, owner: owner, reply: reply, proof: proof}
}

func TestRevokeDuringLogin(t *testing.T) {
	fixture := invitation(t)

	viewer, owner, proof := fixture.viewer, fixture.owner, fixture.proof
	if err := viewer.profile.store.Revoke(t.Context(), owner.Device); err != nil {
		t.Fatal(err)
	}

	_, _, err := viewer.Reveal(t.Context(), signaling.Verification{Local: sampleNonce, Owner: owner, Proof: proof, Resume: true})
	if !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal("登録解除後に再接続を継続した", err)
	}
}

func TestNewComparison(t *testing.T) {
	fixture := invitation(t)

	viewer, owner, reply, proof := fixture.viewer, fixture.owner, fixture.reply, fixture.proof
	if err := viewer.profile.store.Revoke(t.Context(), owner.Device); err != nil {
		t.Fatal(err)
	}

	signed, result, err := viewer.Reveal(t.Context(), signaling.Verification{Local: sampleNonce, Owner: owner, Proof: proof, Resume: false})
	if err != nil {
		t.Fatal(err)
	}

	code, err := reply.Confirm(signed)
	if err != nil {
		t.Fatal(err)
	}

	if !result.Compare || result.Code == "" || code != result.Code {
		t.Fatal("初回の確認コードが両端で一致しない")
	}
}

func TestCancelledComparison(t *testing.T) {
	fixture := invitation(t)
	viewer, owner, proof := fixture.viewer, fixture.owner, fixture.proof
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	if _, _, err := viewer.Reveal(ctx, signaling.Verification{Local: sampleNonce, Owner: owner, Proof: proof, Resume: true}); err != nil {
		t.Fatal(err)
	}

	cancel()

	req := request{Action: "matched", Device: owner.Device, Exchange: exchange{Local: sampleNonce}}
	if err := viewer.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("切断後も照合を確定できた", err)
	}
}

func TestWrongViewerProof(t *testing.T) {
	fixture := invitation(t)
	viewer, owner, proof := fixture.viewer, fixture.owner, fixture.proof

	proof.Signature = ""
	if _, _, err := viewer.Reveal(t.Context(), signaling.Verification{Local: sampleNonce, Owner: owner, Proof: proof, Resume: true}); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("署名のない開示を許した", err)
	}
}
