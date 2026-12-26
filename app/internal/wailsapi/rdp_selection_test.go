package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func TestRDPSelection(t *testing.T) {
	for _, granted := range []bool{false, true} {
		host, req := rdpCandidate(t, granted)

		if got := host.AllowsRDP(t.Context(), req.Exchange.Local); got != granted {
			t.Fatalf("復旧許可が接続方式に反映されません: 許可=%v 選択=%v", granted, got)
		}
	}
}

func TestRDPRevocation(t *testing.T) {
	const hasGrant = true

	host, req := rdpCandidate(t, hasGrant)
	change := pairing.Grants{Sealed: host.profile.sealed, Previous: []pairing.Device{req.Device}}

	if err := host.profile.store.SetRecovery(t.Context(), change); err != nil {
		t.Fatal(err)
	}

	if host.AllowsRDP(t.Context(), req.Exchange.Local) {
		t.Fatal("復旧許可を取り消した相手を RDP に誘導しました")
	}
}

func rdpCandidate(t *testing.T, granted bool) (*Devices, request) {
	t.Helper()

	ctx := t.Context()
	host, viewer := registeredHost(ctx, hostSetup{test: t, automatic: true})
	device := authentication.Identity(viewer)
	device.Binding = testBinding
	store := host.profile.store
	sealed := host.profile.sealed

	if err := store.SetReceiver(ctx, pairing.Reception{Sealed: sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if granted {
		change := pairing.Grants{Sealed: sealed, Selected: []pairing.Device{device}}
		if err := store.SetRecovery(ctx, change); err != nil {
			t.Fatal(err)
		}
	}

	req := incomingWith(ctx, invitationCase{test: t, host: host, viewer: viewer, local: sampleNonce, known: true, inspect: host.Inspect}).req
	msg := signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof}

	if _, decision, err := host.Inspect(ctx, req.Exchange.Local, msg); err != nil || !decision.Ready {
		t.Fatal("端末の照合が完了しません", err)
	}

	return host, req
}
