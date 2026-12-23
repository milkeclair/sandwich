package wailsapi

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

const sampleNonce = "12345678-1234-4234-9234-123456789012"

func registeredReceiver(t *testing.T) *Devices {
	t.Helper()

	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()

	devices := openIdentity(t, identitySource{dir: dir, root: root})
	if err := devices.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := devices.profile.store.SetReceiver(t.Context(), pairing.Reception{Sealed: devices.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	devices.Close()
	reopened := openIdentity(t, identitySource{dir: dir, root: root})
	reopened.profile.origin = "https://sandwich.example/"

	return reopened
}

func TestReceiverRestart(t *testing.T) {
	devices := registeredReceiver(t)

	receiver, err := devices.Receiver(t.Context())
	if err != nil || receiver == nil {
		t.Fatal("受信登録が復元されない", err)
	}

	sig, err := receiver.Sign(t.Context(), sampleNonce)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := base64.RawURLEncoding.DecodeString(sig)
	public, keyErr := receiver.Device.PublicKey()

	input := "sandwich/resume/v1/https://sandwich.example/" + receiver.Device.ID + "/" + sampleNonce
	if err != nil || keyErr != nil || !ed25519.Verify(public, []byte(input), raw) {
		t.Fatal("再開要求を端末鍵で検証できない")
	}
}

func TestReceiverDisabled(t *testing.T) {
	devices := registeredReceiver(t)

	receiver, err := devices.Receiver(t.Context())
	if err != nil || receiver == nil {
		t.Fatal(err)
	}

	if err := devices.profile.store.SetReceiver(t.Context(), pairing.Reception{Sealed: devices.profile.sealed, Enabled: false}); err != nil {
		t.Fatal(err)
	}

	if _, err = receiver.Sign(t.Context(), sampleNonce); err == nil {
		t.Fatal("解除前の要求に署名した")
	}
}

func TestReceiverRotation(t *testing.T) {
	devices := registeredReceiver(t)
	if err := devices.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	if receiver, err := devices.Receiver(t.Context()); receiver != nil || err != nil {
		t.Fatal("再登録で以前の受信設定を引き継いだ", err)
	}
}

func TestReceiverStaleWrite(t *testing.T) {
	devices := registeredReceiver(t)

	before := devices.profile.sealed
	if err := devices.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := devices.profile.store.SetReceiver(t.Context(), pairing.Reception{Sealed: before, Enabled: true}); err == nil {
		t.Fatal("別の端末鍵の受信設定を書き換えた")
	}
}

func TestReceiverNonce(t *testing.T) {
	devices := registeredReceiver(t)

	receiver, err := devices.Receiver(t.Context())
	if err != nil || receiver == nil {
		t.Fatal(err)
	}

	if _, err = receiver.Sign(t.Context(), "invalid"); err == nil {
		t.Fatal("不正な要求に署名した")
	}
}

func TestOtherHost(t *testing.T) {
	devices := registeredReceiver(t)
	if _, _, err := devices.SignHost(t.Context(), "ABCD-EFGH-JKMN", sampleNonce); err == nil {
		t.Fatal("別の端末の受付を署名した")
	}
}

func TestHostFromUI(t *testing.T) {
	devices := registeredReceiver(t)

	receiver, err := devices.Receiver(t.Context())
	if err != nil || receiver == nil {
		t.Fatal("受信登録を取得できない")
	}

	req := request{Action: "sign", Challenge: "host/" + receiver.Device.ID + "/" + sampleNonce}
	if devices.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: false}) == nil {
		t.Fatal("画面から受付署名を取得できた")
	}
}

func TestViewerSignature(t *testing.T) {
	devices := registeredReceiver(t)
	if _, err := devices.Receiver(t.Context()); err != nil {
		t.Fatal(err)
	}

	req := request{Action: "sign", Challenge: "viewer/ABCD-EFGH-JKMN/" + sampleNonce}

	var reply result
	if err := devices.dispatch(t.Context(), operation{req: req, reply: &reply, busy: false}); err != nil || reply.Signature == "" {
		t.Fatal("発信の署名に失敗", err)
	}
}

func TestReceiverDeadline(t *testing.T) {
	devices := registeredReceiver(t)

	receiver, err := devices.Receiver(t.Context())
	if err != nil || receiver == nil {
		t.Fatal("受信登録を取得できない", err)
	}

	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()

	if _, err = receiver.Sign(ctx, sampleNonce); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("登録の読み出し期限を識別できない", err)
	}
}

func TestCancelledReceiver(t *testing.T) {
	devices := registeredReceiver(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancel()

	if _, err := devices.Receiver(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("キャンセル済みの受付で端末を照会しました: %v", err)
	}
}
