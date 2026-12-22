package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

const testBinding = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaabbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

func comparisonRequest(pair participants) request {
	pair.test.Helper()
	t, host, viewer := pair.test, pair.host, pair.viewer
	const (
		origin = "https://example.org/"
		local  = "12345678-1234-4234-8234-123456789012"
		remote = "12345678-1234-4234-8234-123456789013"
	)

	device := authentication.Identity(viewer)
	device.Binding = testBinding
	self := authentication.Identity(host.profile.key)

	invite, commit, err := authentication.Invite(authentication.Offer{Origin: origin, Viewer: authentication.Identity(viewer), Target: self.ID, Nonce: remote})
	if err != nil {
		t.Fatal(err)
	}

	req := request{Action: "accept", Device: device, Exchange: exchange{Local: local, Remote: remote, Commitment: commit}}

	var reply result
	if err := host.dispatch(t.Context(), operation{req: req, reply: &reply, busy: true}); err != nil {
		t.Fatal(err)
	}

	self.Binding = testBinding

	proof, _, err := invite.Reveal(authentication.Disclosure{Viewer: viewer, Host: self, Remote: local, Proof: reply.Proof, Known: true})
	if err != nil {
		t.Fatal(err)
	}

	req.Action = "compare"
	req.Exchange.Proof = proof

	return req
}

func beforeCheck(setup hostSetup) (*Devices, request) {
	setup.test.Helper()
	t := setup.test
	ctx := t.Context()
	host, viewer := registeredHost(ctx, setup)
	req := comparisonRequest(participants{test: t, host: host, viewer: viewer})

	var compared result
	if err := host.dispatch(ctx, operation{req: req, reply: &compared, busy: true}); err != nil {
		t.Fatal(err)
	}

	if compared.Compare || compared.Automatic != setup.automatic {
		t.Fatal("登録済みの相手の承認設定が違います")
	}

	req.Action = "checked"
	confirm := comparison{proof: verification{receipt: req.Exchange.Proof.Signature}}
	req.Exchange.Proof.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(viewer, confirm.confirmation()))

	return host, req
}

func pendingHost(setup hostSetup) (*Devices, request) {
	setup.test.Helper()
	t := setup.test

	host, req := beforeCheck(setup)
	if err := host.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	return host, request{Device: req.Device, Exchange: exchange{Local: req.Exchange.Local}}
}

func TestWithdrawApproval(t *testing.T) {
	host, req := beforeCheck(hostSetup{test: t, automatic: true})
	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if err := host.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("自動許可の取り消し後に承認できた err=%v", err)
	}
}

func TestForgetBeforeApproval(t *testing.T) {
	host, req := pendingHost(hostSetup{test: t, automatic: false})

	req.Action = "consent"
	if err := host.profile.store.Revoke(t.Context(), req.Device); err != nil {
		t.Fatal(err)
	}

	if err := host.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("登録を解除した相手を照合なしで承認できた err=%v", err)
	}
}

func TestKeepApproval(t *testing.T) {
	host, req := beforeCheck(hostSetup{test: t, automatic: true})
	if err := host.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}
}

func TestManualApproval(t *testing.T) {
	host, req := pendingHost(hostSetup{test: t, automatic: false})
	consent(t, host, req)

	if !host.StartHost(req.Exchange.Local) {
		t.Fatal("手動許可を確定できない")
	}
}

type hostSetup struct {
	test      *testing.T
	automatic bool
}

func registeredHost(ctx context.Context, setup hostSetup) (*Devices, ed25519.PrivateKey) {
	t := setup.test
	t.Helper()

	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "devices.db"))
	if err != nil {
		t.Fatal(err)
	}

	host := &Devices{profile: profile{origin: "https://example.org/", store: pairing.Store{DB: conn}}}
	t.Cleanup(host.Close)

	_, host.profile.key, err = ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	_, viewer, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := authentication.Identity(viewer)

	device.Binding = testBinding
	if err := host.profile.store.Register(ctx, device); err != nil {
		t.Fatal(err)
	}

	if err := host.profile.store.SetApproval(ctx, pairing.Approval{Device: device, Automatic: setup.automatic}); err != nil {
		t.Fatal(err)
	}

	return host, viewer
}
