package pairing

import (
	"crypto/ed25519"
	"errors"
	"strings"
	"testing"
)

func granted(t *testing.T) Store {
	t.Helper()

	store := approved(t)
	if err := store.SetReceiver(t.Context(), Reception{Sealed: nil, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetRecovery(t.Context(), Grants{Sealed: nil, Previous: nil, Selected: []Device{sample}}); err != nil {
		t.Fatal(err)
	}

	return store
}

func another(t *testing.T, store Store) Device {
	t.Helper()
	device := FromKey(make(ed25519.PublicKey, ed25519.PublicKeySize))

	device.Binding = strings.Repeat("e", 64)
	if err := store.Register(t.Context(), device); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), Approval{Device: device, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	return device
}

func TestRecoverySelection(t *testing.T) {
	store := granted(t)

	other := another(t, store)
	if ok, err := store.Recovery(t.Context(), nil, other); err != nil || ok {
		t.Fatal("導入後に自動許可した相手が復旧できます", err)
	}
}

func TestRecoveryRollback(t *testing.T) {
	ctx := t.Context()
	store := granted(t)
	other := another(t, store)
	stale := sample

	stale.Binding = strings.Repeat("d", 64)
	if err := store.SetRecovery(ctx, Grants{Sealed: nil, Previous: []Device{sample}, Selected: []Device{other, stale}}); !errors.Is(err, ErrKey) {
		t.Fatal("以前の登録で許可を更新できました", err)
	}

	if ok, err := store.Recovery(ctx, nil, other); err != nil || ok {
		t.Fatal("先頭の相手だけが許可されました", err)
	}

	if ok, err := store.Recovery(ctx, nil, sample); err != nil || !ok {
		t.Fatal("元の許可が失われました", err)
	}
}

func TestRecoveryApproval(t *testing.T) {
	ctx := t.Context()

	store := granted(t)
	if err := store.SetApproval(ctx, Approval{Device: sample, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(ctx, Approval{Device: sample, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	if ok, err := store.Recovery(ctx, nil, sample); err != nil || ok {
		t.Fatal("自動許可を戻すと復旧許可が復活しました", err)
	}
}

func TestRecoveryReceiver(t *testing.T) {
	ctx := t.Context()

	store := granted(t)
	if err := store.SetReceiver(ctx, Reception{Sealed: nil, Enabled: false}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetReceiver(ctx, Reception{Sealed: nil, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if ok, err := store.Recovery(ctx, nil, sample); err != nil || ok {
		t.Fatal("受信登録を戻すと復旧許可が復活しました", err)
	}
}

func TestClearRecovery(t *testing.T) {
	store := granted(t)

	ctx := t.Context()
	if err := store.SetRecovery(ctx, Grants{Sealed: nil, Previous: []Device{sample}, Selected: nil}); err != nil {
		t.Fatal(err)
	}

	if ok, err := store.Recovery(ctx, nil, sample); err != nil || ok {
		t.Fatal("許可を空にしても復旧できます", err)
	}

	if ok, err := store.Automatic(ctx, sample); err != nil || !ok {
		t.Fatal("通常画面の自動許可も消えました", err)
	}
}

func TestRecoveryReplaced(t *testing.T) {
	store := granted(t)
	ctx := t.Context()

	other := another(t, store)
	if err := store.SetRecovery(ctx, Grants{Sealed: nil, Previous: []Device{sample}, Selected: []Device{other}}); err != nil {
		t.Fatal(err)
	}

	if ok, err := store.Recovery(ctx, nil, other); err != nil || !ok {
		t.Fatal("新しく選択した相手が復旧できません", err)
	}

	if ok, err := store.Recovery(ctx, nil, sample); err != nil || ok {
		t.Fatal("選択を外した相手が復旧できます", err)
	}
}

func TestRecoveryWithoutReceiver(t *testing.T) {
	store := approved(t)
	if err := store.SetRecovery(t.Context(), Grants{Sealed: nil, Previous: nil, Selected: []Device{sample}}); !errors.Is(err, ErrKey) {
		t.Fatal("受信登録のない端末で復旧を許可できました", err)
	}
}

func TestRecoveryManual(t *testing.T) {
	store := granted(t)
	if err := store.SetApproval(t.Context(), Approval{Device: sample, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetRecovery(t.Context(), Grants{Sealed: nil, Previous: nil, Selected: []Device{sample}}); !errors.Is(err, ErrKey) {
		t.Fatal("手動許可の端末で復旧を許可できました", err)
	}
}

func TestStandbyIdentity(t *testing.T) {
	store := granted(t)
	if ok, err := store.Standby(t.Context(), []byte("other")); err != nil || ok {
		t.Fatal("異なる端末登録の復旧許可を使いました", err)
	}
}
