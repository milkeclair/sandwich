package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const viewerNonce = "12345678-1234-4234-9234-123456789013"

type incomingCase struct {
	test  *testing.T
	known bool
}

func incomingHost(ctx context.Context, setup incomingCase) (*Devices, inspected) {
	setup.test.Helper()
	t, known := setup.test, setup.known
	host, viewer := registeredHost(ctx, hostSetup{test: t, automatic: true})

	return host, incomingWith(ctx, invitationCase{test: t, host: host, viewer: viewer, local: sampleNonce, known: known, inspect: host.Inspect})
}

type inspector func(context.Context, string, signaling.Incoming) (authentication.Proof, signaling.Decision, error)

type participants struct {
	test   *testing.T
	host   *Devices
	viewer ed25519.PrivateKey
}

type inspected struct {
	req      request
	decision signaling.Decision
}

type challenge struct {
	device pairing.Device
	proof  authentication.Proof
	code   string
}

type invitationCase struct {
	participants
	local   string
	known   bool
	inspect inspector
}

func (setup invitationCase) challenge(ctx context.Context) challenge {
	setup.test.Helper()
	t, host, viewer := setup.test, setup.host, setup.viewer
	local, known, inspect := setup.local, setup.known, setup.inspect
	self := authentication.Identity(host.profile.key)
	device := authentication.Identity(viewer)

	invite, commit, err := authentication.Invite(authentication.Offer{Origin: host.profile.origin, Viewer: device, Target: self.ID, Nonce: viewerNonce})
	if err != nil {
		t.Fatal(err)
	}

	device.Binding = testBinding
	msg := signaling.Incoming{Type: "request", Device: device, Nonce: viewerNonce, Commitment: commit}

	proof, _, err := inspect(ctx, local, msg)
	if err != nil {
		t.Fatal(err)
	}

	self.Binding = testBinding

	reveal, code, err := invite.Reveal(authentication.Disclosure{Viewer: viewer, Host: self, Remote: local, Proof: proof, Known: known})
	if err != nil {
		t.Fatal(err)
	}

	return challenge{device: device, proof: reveal, code: code}
}

func incomingWith(ctx context.Context, setup invitationCase) inspected {
	setup.test.Helper()
	t, viewer, local := setup.test, setup.viewer, setup.local
	attempt := setup.challenge(ctx)

	_, decision, err := setup.inspect(ctx, local, signaling.Incoming{Type: "viewerKey", Proof: attempt.proof})
	if err != nil || decision.Code != attempt.code {
		t.Fatal("両端の照合結果が一致しない", err)
	}

	check := comparison{proof: verification{receipt: attempt.proof.Signature}}
	signature := ed25519.Sign(viewer, check.confirmation())
	req := request{Device: attempt.device, Action: "consent", Exchange: exchange{Local: local}}
	req.Exchange.Proof.Signature = base64.RawURLEncoding.EncodeToString(signature)

	return inspected{req: req, decision: decision}
}
