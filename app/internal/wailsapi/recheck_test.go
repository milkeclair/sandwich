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

func beforeCheck(t *testing.T, automatic bool) (*Devices, request) {
	t.Helper()
	const (
		origin = "https://example.org/"
		local  = "12345678-1234-4234-8234-123456789012"
		remote = "12345678-1234-4234-8234-123456789013"
	)
	ctx := t.Context()
	host, viewer := registeredHost(ctx, hostSetup{test: t, automatic: automatic})
	device := authentication.Identity(viewer)
	device.Binding = testBinding
	self := authentication.Identity(host.profile.key)

	invite, commit, err := authentication.Invite(origin, authentication.Identity(viewer), self.ID, remote)
	if err != nil {
		t.Fatal(err)
	}

	req := request{Action: "accept", Device: device, Exchange: exchange{Local: local, Remote: remote, Commitment: commit}}

	var reply result
	if err := host.dispatch(ctx, req, &reply, true); err != nil {
		t.Fatal(err)
	}

	self.Binding = testBinding

	proof, _, err := invite.Reveal(viewer, self, local, reply.Proof, true)
	if err != nil {
		t.Fatal(err)
	}

	req.Action = "compare"
	req.Exchange.Proof = proof

	var compared result
	if err := host.dispatch(ctx, req, &compared, true); err != nil {
		t.Fatal(err)
	}

	if compared.Compare || compared.Automatic != automatic {
		t.Fatal("登録済みの相手の承認設定が違います")
	}

	req.Action = "checked"
	confirm := comparison{proof: verification{receipt: proof.Signature}}
	req.Exchange.Proof.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(viewer, confirm.confirmation()))

	return host, req
}

func pendingHost(t *testing.T, automatic bool) (*Devices, request) {
	t.Helper()

	host, req := beforeCheck(t, automatic)
	if err := host.dispatch(t.Context(), req, &result{}, true); err != nil {
		t.Fatal(err)
	}

	return host, request{Device: req.Device, Exchange: exchange{Local: req.Exchange.Local}}
}

func TestWithdrawApproval(t *testing.T) {
	host, req := beforeCheck(t, true)
	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if err := host.dispatch(t.Context(), req, &result{}, true); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("自動許可の取り消し後に承認できた err=%v", err)
	}
}

func TestForgetBeforeApproval(t *testing.T) {
	host, req := pendingHost(t, false)

	req.Action = "consent"
	if err := host.profile.store.Revoke(t.Context(), req.Device); err != nil {
		t.Fatal(err)
	}

	if err := host.dispatch(t.Context(), req, &result{}, true); !errors.Is(err, pairing.ErrKey) {
		t.Fatalf("登録を解除した相手を照合なしで承認できた err=%v", err)
	}
}

func TestKeepApproval(t *testing.T) {
	host, req := beforeCheck(t, true)
	if err := host.dispatch(t.Context(), req, &result{}, true); err != nil {
		t.Fatal(err)
	}
}

func TestManualApproval(t *testing.T) {
	host, req := pendingHost(t, false)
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
