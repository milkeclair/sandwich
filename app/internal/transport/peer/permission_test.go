package peer

import (
	"context"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestRevokeBeforeName(t *testing.T) {
	host, viewer := devices(t)
	first, _ := host.exchange(t, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	sender, err := first.Open(ctx, authentication.RDP)
	if err != nil {
		t.Fatal(err)
	}

	if err := host.store.Revoke(ctx, host.setup.Target); err != nil {
		t.Fatal(err)
	}

	if err := sender.SendName(ctx, "pc.example"); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("登録を取り消した相手に照合名を送信しました", err)
	}
}

func TestManualBeforeName(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.VNC, authentication.VNC
	first, _ := host.exchange(t, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	sender, err := first.OpenVNC(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := host.store.SetApproval(ctx, pairing.Approval{Device: host.setup.Target, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if err := sender.SendName(ctx, "pc.example"); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("自動許可を解除した相手に照合名を送信しました", err)
	}
}

func TestRevokeBeforeRead(t *testing.T) {
	host, viewer := devices(t)
	first, second := host.exchange(t, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	sender, err := first.Open(ctx, authentication.RDP)
	if err != nil {
		t.Fatal(err)
	}

	receiver, err := second.Open(ctx, authentication.RDP)
	if err != nil {
		t.Fatal(err)
	}

	if err := sender.SendName(ctx, "pc.example"); err != nil {
		t.Fatal(err)
	}

	if err := viewer.store.Revoke(ctx, viewer.setup.Target); err != nil {
		t.Fatal(err)
	}

	if name, err := receiver.ReadName(ctx); name != "" || !errors.Is(err, pairing.ErrKey) {
		t.Fatal("登録を取り消した接続先の名前が返りました", err)
	}
}

func TestWithdrawBeforeName(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.VNC, authentication.VNC
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if err := host.store.SetReceiver(ctx, pairing.Reception{Sealed: nil, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if err := host.store.SetRecovery(ctx, pairing.Grants{Sealed: nil, Previous: nil, Selected: []pairing.Device{host.setup.Target}}); err != nil {
		t.Fatal(err)
	}

	host.setup.Allowed = func(run context.Context, device pairing.Device) (bool, error) {
		return host.store.Recovery(run, nil, device)
	}

	first, _ := host.exchange(t, viewer)

	sender, err := first.OpenVNC(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := host.store.SetRecovery(ctx, pairing.Grants{Sealed: nil, Previous: []pairing.Device{host.setup.Target}, Selected: nil}); err != nil {
		t.Fatal(err)
	}

	if err := sender.SendName(ctx, "pc.example"); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("復旧許可を解除した相手に照合名を送信しました", err)
	}
}
