package wailsapi

import (
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestStandbyRevoked(t *testing.T) {
	host, req := grantHost(t)

	host.profile.tickets.Dir = t.TempDir()
	if grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("復旧許可を保存できません")
	}

	ctx := t.Context()

	receiver, err := host.Standby(ctx)
	if err != nil || receiver == nil {
		t.Fatal("復旧受付を開始できません", err)
	}

	if err := host.profile.store.SetRecovery(ctx, pairing.Grants{Sealed: host.profile.sealed, Previous: req.Device.Selected, Selected: nil}); err != nil {
		t.Fatal(err)
	}

	if _, err := receiver.Sign(ctx, sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("復旧許可を全て解除した後も受付再開に署名しました", err)
	}
}

func TestStandbyRemaining(t *testing.T) {
	host, req := grantHost(t)
	host.profile.tickets.Dir = t.TempDir()
	ctx := t.Context()
	other := pairing.FromKey(make([]byte, 32))

	other.Binding = testBinding
	if err := host.profile.store.Register(ctx, other); err != nil {
		t.Fatal(err)
	}

	if err := host.profile.store.SetApproval(ctx, pairing.Approval{Device: other, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	req.Device.Selected = append(req.Device.Selected, other)
	if grantRequest(t, grantCase{host: host, selection: req, allowed: true}).Failed {
		t.Fatal("復旧許可を保存できません")
	}

	receiver, err := host.Standby(ctx)
	if err != nil || receiver == nil {
		t.Fatal("復旧受付を開始できません", err)
	}

	if err := host.profile.store.Revoke(ctx, other); err != nil {
		t.Fatal(err)
	}

	if signature, err := receiver.Sign(ctx, sampleNonce); err != nil || signature == "" {
		t.Fatal("復旧許可が残る間に受付を再開できません", err)
	}
}
