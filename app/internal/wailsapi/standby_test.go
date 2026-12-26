package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func TestStandbyEmpty(t *testing.T) {
	host := registeredReceiver(t)
	if receiver, err := host.Standby(t.Context()); err != nil || receiver != nil {
		t.Fatal("復旧を許可した相手がいない状態で受付できました", err)
	}
}

func TestStandbySelected(t *testing.T) {
	host := registeredReceiver(t)
	ctx := t.Context()
	device := pairing.FromKey(make([]byte, 32))

	device.Binding = testBinding
	if err := host.profile.store.Register(ctx, device); err != nil {
		t.Fatal(err)
	}

	if err := host.profile.store.SetApproval(ctx, pairing.Approval{Device: device, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	if err := host.profile.store.SetRecovery(ctx, pairing.Grants{Sealed: host.profile.sealed, Previous: nil, Selected: []pairing.Device{device}}); err != nil {
		t.Fatal(err)
	}

	receiver, err := host.Standby(ctx)
	if err != nil || receiver == nil || receiver.Device != authentication.Identity(host.profile.key) {
		t.Fatal("現在の端末で復旧を待機できません", err)
	}
}

func TestRecoveryUnselected(t *testing.T) {
	ctx := t.Context()

	host, viewer := registeredHost(t.Context(), hostSetup{test: t, automatic: true})
	if err := host.profile.store.SetReceiver(ctx, pairing.Reception{Sealed: host.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	received := incomingWith(ctx, invitationCase{test: t, host: host, viewer: viewer, local: sampleNonce, known: true, inspect: host.InspectRecovery})

	req, decision := received.req, received.decision
	if decision.Automatic {
		t.Fatal("通常の自動許可だけで復旧が進みました")
	}

	_, result, err := host.InspectRecovery(ctx, sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err == nil || result.Ready {
		t.Fatal("拒否した着信に確認署名を送ると復旧できました")
	}
}

func TestRecoverySelected(t *testing.T) {
	ctx := t.Context()
	host, viewer := registeredHost(t.Context(), hostSetup{test: t, automatic: true})
	device := authentication.Identity(viewer)
	device.Binding = testBinding

	if err := host.profile.store.SetReceiver(ctx, pairing.Reception{Sealed: host.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if err := host.profile.store.SetRecovery(ctx, pairing.Grants{Sealed: host.profile.sealed, Previous: nil, Selected: []pairing.Device{device}}); err != nil {
		t.Fatal(err)
	}

	req := incomingWith(ctx, invitationCase{test: t, host: host, viewer: viewer, local: sampleNonce, known: true, inspect: host.InspectRecovery}).req

	_, decision, err := host.InspectRecovery(ctx, sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || !decision.Ready {
		t.Fatal("導入時に確認した端末を許可できません", err)
	}
}

func TestWithdrawBeforeCheck(t *testing.T) {
	ctx := t.Context()
	host, viewer := registeredHost(ctx, hostSetup{test: t, automatic: true})
	device := authentication.Identity(viewer)
	device.Binding = testBinding
	store := host.profile.store

	if err := store.SetReceiver(ctx, pairing.Reception{Sealed: host.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	selected := []pairing.Device{device}
	if err := store.SetRecovery(ctx, pairing.Grants{Sealed: host.profile.sealed, Selected: selected}); err != nil {
		t.Fatal(err)
	}

	invitation := incomingWith(ctx, invitationCase{test: t, host: host, viewer: viewer, local: sampleNonce, known: true, inspect: host.InspectRecovery})
	if !invitation.decision.Automatic {
		t.Fatal("撤回前の復旧許可を確認できません")
	}

	if err := store.SetRecovery(ctx, pairing.Grants{Sealed: host.profile.sealed, Previous: selected}); err != nil {
		t.Fatal(err)
	}

	checked := signaling.Incoming{Type: "checked", Proof: invitation.req.Exchange.Proof}

	_, decision, err := host.InspectRecovery(ctx, sampleNonce, checked)
	if err != nil || decision.Ready {
		t.Fatal("確認中に復旧許可を取り消した端末が準備完了になりました", err)
	}
}
