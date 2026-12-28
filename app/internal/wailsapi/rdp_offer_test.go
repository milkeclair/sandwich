package wailsapi

import (
	"context"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func checkedHost(t *testing.T) (*Devices, request) {
	t.Helper()

	host, received := incomingHost(t.Context(), incomingCase{test: t, known: true})
	req := received.req

	if err := host.profile.store.SetReceiver(t.Context(), pairing.Reception{Sealed: host.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if err := host.profile.store.SetRecovery(t.Context(), pairing.Grants{Sealed: host.profile.sealed, Previous: nil, Selected: []pairing.Device{req.Device}}); err != nil {
		t.Fatal(err)
	}

	_, decision, err := host.Inspect(t.Context(), sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || !decision.Ready {
		t.Fatal("端末の照合が完了しません", err)
	}

	return host, req
}

func TestOfferPending(t *testing.T) {
	host, _ := incomingHost(t.Context(), incomingCase{test: t, known: true})
	if _, _, err := host.OfferRDP(t.Context(), sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("確認署名の到着前に復旧できました", err)
	}
}

func TestOfferManual(t *testing.T) {
	host, received := incomingHost(t.Context(), incomingCase{test: t, known: false})
	req := received.req

	_, _, err := host.Inspect(t.Context(), sampleNonce, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil {
		t.Fatal(err)
	}

	var reply result
	if err = host.compare(t.Context(), req, &reply); err != nil || !reply.Ready {
		t.Fatal("手動許可できません", err)
	}

	if _, _, err = host.OfferRDP(t.Context(), sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("初回の手動許可で復旧できました", err)
	}
}

func TestOfferOtherConnection(t *testing.T) {
	host, _ := checkedHost(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	if _, _, err := host.OfferRDP(ctx, sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("別の通信で復旧できました", err)
	}
}

func TestOfferWithdrawal(t *testing.T) {
	host, req := checkedHost(t)
	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if _, _, err := host.OfferRDP(t.Context(), sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("撤回後に復旧できました", err)
	}
}

func TestOfferAfterSharing(t *testing.T) {
	host, _ := checkedHost(t)
	if !host.StartHost(sampleNonce) {
		t.Fatal("通常共有が開始できません")
	}

	if _, _, err := host.OfferRDP(t.Context(), sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("共有済みの着信を再利用できました", err)
	}
}

func TestOfferConsumed(t *testing.T) {
	host, _ := checkedHost(t)
	_, key, err := host.claimIncoming(t.Context(), sampleNonce, authentication.RDP)
	defer clear(key)

	if err != nil {
		t.Fatal(err)
	}

	if _, _, err = host.OfferRDP(t.Context(), sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("復旧済みの着信を再利用できました", err)
	}
}

func TestSharingAfterOffer(t *testing.T) {
	host, _ := checkedHost(t)
	_, key, err := host.claimIncoming(t.Context(), sampleNonce, authentication.RDP)
	defer clear(key)

	if err != nil {
		t.Fatal(err)
	}

	if host.StartHost(sampleNonce) {
		t.Fatal("復旧済みの着信で通常共有できました")
	}
}

func TestOfferOtherNonce(t *testing.T) {
	host, _ := checkedHost(t)
	if _, _, err := host.OfferRDP(t.Context(), viewerNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("別の着信で復旧できました", err)
	}
}

func TestOfferApproval(t *testing.T) {
	host, req := checkedHost(t)
	setup, key, err := host.claimIncoming(t.Context(), sampleNonce, authentication.RDP)
	defer clear(key)

	if err != nil {
		t.Fatal(err)
	}

	if err = host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	allowed, err := setup.Allowed(t.Context(), setup.Target)
	if err != nil || allowed {
		t.Fatal("署名後に自動許可の撤回を検知できません", err)
	}
}

func TestOfferRegistration(t *testing.T) {
	host, _ := checkedHost(t)
	ctx := t.Context()
	setup, key, err := host.claimIncoming(ctx, sampleNonce, authentication.RDP)
	defer clear(key)

	if err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(ctx, setup.Target); err != nil || !ok {
		t.Fatal("有効な受信登録で復旧できません", err)
	}

	if err := host.profile.store.SetReceiver(ctx, pairing.Reception{Sealed: host.profile.sealed, Enabled: false}); err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(ctx, setup.Target); err != nil || ok {
		t.Fatal("受信登録を解除しても復旧できます", err)
	}
}

func TestPhysicalSignInNeedsCurrentRecoveryGrant(t *testing.T) {
	host, req := checkedHost(t)
	ctx := t.Context()
	setup, key, err := host.claimIncoming(ctx, sampleNonce, authentication.PhysicalSignIn)
	defer clear(key)

	if err != nil || setup.Purpose != authentication.PhysicalSignIn {
		t.Fatal("登録済み相手の物理サインインを照合できなかった", err)
	}

	if ok, err := setup.Allowed(ctx, setup.Target); err != nil || !ok {
		t.Fatal("現在の復旧許可を受け入れなかった", err)
	}

	if err := host.profile.store.SetRecovery(ctx, pairing.Grants{
		Sealed: host.profile.sealed, Previous: []pairing.Device{req.Device}, Selected: nil,
	}); err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(ctx, setup.Target); err != nil || ok {
		t.Fatal("復旧許可を撤回した端末に物理サインインを許可した", err)
	}
}
