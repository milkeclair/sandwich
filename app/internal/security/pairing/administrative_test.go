package pairing

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdministrativeGrant(t *testing.T) {
	ctx := t.Context()
	file := filepath.Join(t.TempDir(), "devices.db")
	store := open(t, file)

	if err := store.Register(ctx, sample); err != nil {
		t.Fatal(err)
	}

	checkInitialGrant(t, store)
	grant := AdministrativeGrant{Device: sample, Allowed: true}

	if err := store.SetAdministrative(ctx, grant); err != nil {
		t.Fatal(err)
	}

	second := open(t, file)
	checkSavedGrant(t, second)

	grant.Allowed = false
	if err := second.SetAdministrative(ctx, grant); err != nil || store.Administrative(ctx, sample) {
		t.Fatal("別の接続で取り消した許可が残っている", err)
	}
}

func TestAdministrativeRebind(t *testing.T) {
	ctx := t.Context()
	store := open(t, filepath.Join(t.TempDir(), "devices.db"))

	if err := store.Register(ctx, sample); err != nil {
		t.Fatal(err)
	}

	grant := AdministrativeGrant{Device: sample, Allowed: true}
	if err := store.SetAdministrative(ctx, grant); err != nil {
		t.Fatal(err)
	}

	rebound := sample
	rebound.Binding = strings.Repeat("b", len(rebound.Binding))

	if err := store.Register(ctx, rebound); err != nil {
		t.Fatal(err)
	}

	if store.Administrative(ctx, sample) || store.Administrative(ctx, rebound) {
		t.Fatal("再登録に以前の許可が引き継がれた")
	}

	if err := store.SetAdministrative(ctx, grant); !errors.Is(err, ErrKey) {
		t.Fatal("古い登録で管理操作を許可できた", err)
	}
}

func checkInitialGrant(t *testing.T, store Store) {
	t.Helper()

	if store.Administrative(t.Context(), sample) {
		t.Fatal("登録だけで管理操作が許可された")
	}
}

func checkSavedGrant(t *testing.T, store Store) {
	t.Helper()

	ctx := t.Context()
	if !store.Administrative(ctx, sample) {
		t.Fatal("保存した許可を再読み込みできない")
	}

	entries, err := store.List(ctx)
	if err != nil || len(entries) != 1 || !entries[0].Administrative {
		t.Fatal(entries, err)
	}
}
