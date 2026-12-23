//go:build linux && !android

package wailsapi

import (
	"crypto/ed25519"
	"errors"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func sharedRegistration(t *testing.T) (*Devices, *Devices) {
	t.Helper()
	ctx := t.Context()
	path := testConfig(t)

	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(root)
	owner := openIdentity(t, identitySource{dir: filepath.Dir(path), root: root})

	owner.profile.origin = firstOrigin
	if err := owner.rotate(ctx); err != nil {
		t.Fatal(err)
	}

	grantViewer(t, owner)

	unlock := signingKey(t, identitySource{dir: filepath.Dir(path), root: root})
	defer clear(unlock)

	service, err := openRegistration(ctx, registration{origin: firstOrigin, path: path, unlock: unlock})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(service.Close)

	return owner, service
}

func TestSharedWithdrawal(t *testing.T) {
	owner, service := sharedRegistration(t)
	ctx := t.Context()

	receiver, err := service.Standby(ctx)
	if err != nil || receiver == nil {
		t.Fatal("復旧受付を開始できません", err)
	}

	req := selection{Action: "recovery-save"}
	req.Device.Self = authentication.Identity(owner.profile.key)

	req.Device.Selected = []pairing.Device{}
	reviewGrants(t, owner)

	if grantRequest(t, grantCase{host: owner, selection: req, allowed: true}).Failed {
		t.Fatal("通常画面で復旧許可を取り消せません")
	}

	if _, err := receiver.Sign(ctx, sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("取り消した許可で受付を再開しました", err)
	}
}

func TestSharedReservation(t *testing.T) {
	owner, service := sharedRegistration(t)

	ctx := t.Context()
	if receiver, err := service.Standby(ctx); err != nil || receiver == nil {
		t.Fatal("復旧受付を開始できません", err)
	}

	if _, err := owner.Receiver(ctx); !errors.Is(err, signaling.ErrInUse) {
		t.Fatal("復旧中に通常受付も開始しました", err)
	}
}

func TestSharedHandoff(t *testing.T) {
	owner, service := sharedRegistration(t)
	ctx := t.Context()

	before, err := service.Standby(ctx)
	if err != nil || before == nil {
		t.Fatal("復旧受付を開始できません", err)
	}

	service.Close()

	after, err := owner.Receiver(ctx)
	if err != nil || after == nil || after.Device != before.Device {
		t.Fatal("同じ端末として通常受付を再開できません", err)
	}
}

func TestSharedRotation(t *testing.T) {
	owner, service := sharedRegistration(t)
	ctx := t.Context()

	before, err := service.Standby(ctx)
	if err != nil || before == nil {
		t.Fatal("復旧受付を開始できません", err)
	}

	if err := owner.rotate(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := before.Sign(ctx, sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("再登録前の鍵で受付を再開しました", err)
	}
}

func grantViewer(t *testing.T, owner *Devices) {
	t.Helper()

	ctx := t.Context()
	if err := owner.profile.store.SetReceiver(ctx, pairing.Reception{Sealed: owner.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	viewer := pairing.FromKey(make(ed25519.PublicKey, ed25519.PublicKeySize))

	viewer.Binding = testBinding
	if err := owner.profile.store.Register(ctx, viewer); err != nil {
		t.Fatal(err)
	}

	if err := owner.profile.store.SetApproval(ctx, pairing.Approval{Device: viewer, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	req := selection{Action: "recovery-save"}
	req.Device.Self = authentication.Identity(owner.profile.key)

	req.Device.Selected = []pairing.Device{viewer}
	reviewGrants(t, owner)

	if grantRequest(t, grantCase{host: owner, selection: req, allowed: true}).Failed {
		t.Fatal("通常画面で復旧を許可できません")
	}
}
