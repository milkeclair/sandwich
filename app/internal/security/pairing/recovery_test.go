package pairing

import (
	"bytes"
	"strings"
	"testing"
)

func TestRecoveryRotation(t *testing.T) {
	ctx := t.Context()
	store := approved(t)

	next := bytes.Repeat([]byte{1}, 60)
	if err := store.ReplaceIdentity(ctx, nil, next); err != nil {
		t.Fatal(err)
	}

	if err := store.SetReceiver(ctx, Reception{Sealed: next, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.Register(ctx, sample); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(ctx, Approval{Device: sample, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetRecovery(ctx, Grants{Sealed: next, Previous: nil, Selected: []Device{sample}}); err != nil {
		t.Fatal(err)
	}

	if ok, err := store.Recovery(ctx, next, sample); err != nil || !ok {
		t.Fatal("現在の鍵で復旧できません", err)
	}

	if ok, err := store.Recovery(ctx, nil, sample); err != nil || ok {
		t.Fatal("以前の受信鍵で復旧できました", err)
	}
}

func TestRecoveryBinding(t *testing.T) {
	ctx := t.Context()

	store := approved(t)
	if err := store.SetReceiver(ctx, Reception{Sealed: nil, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetRecovery(ctx, Grants{Sealed: nil, Previous: nil, Selected: []Device{sample}}); err != nil {
		t.Fatal(err)
	}

	next := sample

	next.Binding = strings.Repeat("c", 64)
	if err := store.Register(ctx, next); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(ctx, Approval{Device: next, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	if ok, err := store.Recovery(ctx, nil, sample); err != nil || ok {
		t.Fatal("再登録前の相手が復旧できました", err)
	}
}

func TestRecoveryDefault(t *testing.T) {
	ctx := t.Context()

	store := approved(t)
	if err := store.SetReceiver(ctx, Reception{Sealed: nil, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if ok, err := store.Recovery(ctx, nil, sample); err != nil || ok {
		t.Fatal("通常の自動許可だけで復旧できます", err)
	}
}
