package pairing

import (
	"path/filepath"
	"testing"
)

func savedScreen(t *testing.T) Store {
	t.Helper()

	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), Approval{Device: sample, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.SaveScreen(t.Context(), sample, []byte("sealed")); err != nil {
		t.Fatal(err)
	}

	return store
}

func TestSingleUse(t *testing.T) {
	store := savedScreen(t)

	first, err := store.TakeScreen(t.Context(), sample)
	if err != nil || string(first) != "sealed" {
		t.Fatal(err)
	}

	next, err := store.TakeScreen(t.Context(), sample)
	if err != nil || next != nil {
		t.Fatal("消費済みの情報が残った", err)
	}
}

func TestScreenWithdrawal(t *testing.T) {
	store := savedScreen(t)
	if err := store.SetApproval(t.Context(), Approval{Device: sample, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), Approval{Device: sample, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	ticket, err := store.TakeScreen(t.Context(), sample)
	if err != nil || ticket != nil {
		t.Fatal("自動許可の解除前の情報が残った", err)
	}
}

func TestScreenReplacement(t *testing.T) {
	store := savedScreen(t)
	other := sample

	other.Binding = "ccccccccccccccccccccccccccccccccdddddddddddddddddddddddddddddddd"
	if err := store.Register(t.Context(), other); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), Approval{Device: other, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	ticket, err := store.TakeScreen(t.Context(), other)
	if err != nil || ticket != nil {
		t.Fatal("再登録前の情報が残った", err)
	}
}
