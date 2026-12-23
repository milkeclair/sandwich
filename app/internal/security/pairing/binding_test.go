package pairing

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func approved(t *testing.T) Store {
	t.Helper()

	store := open(t, filepath.Join(t.TempDir(), "devices.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), Approval{Device: sample, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	return store
}

func TestNewBinding(t *testing.T) {
	store := approved(t)
	next := sample

	next.Binding = strings.Repeat("c", 64)
	if known, err := store.Known(t.Context(), next); err != nil || known {
		t.Fatal("新しい登録で再照合が省略された", err)
	}
}

func TestResetApproval(t *testing.T) {
	store := approved(t)
	next := sample

	next.Binding = strings.Repeat("c", 64)
	if err := store.Register(t.Context(), next); err != nil {
		t.Fatal(err)
	}

	if automatic, err := store.Automatic(t.Context(), next); err != nil || automatic {
		t.Fatal("以前の許可が残った", err)
	}
}

func TestSameBinding(t *testing.T) {
	store := approved(t)
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if automatic, err := store.Automatic(t.Context(), sample); err != nil || !automatic {
		t.Fatal("再接続で許可が消えた", err)
	}
}

func TestOldApproval(t *testing.T) {
	store := approved(t)
	next := sample

	next.Binding = strings.Repeat("c", 64)
	if err := store.Register(t.Context(), next); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), Approval{Device: sample, Automatic: true}); !errors.Is(err, ErrKey) {
		t.Fatal("古い一覧から許可できた", err)
	}
}

func TestMissingBinding(t *testing.T) {
	store := approved(t)
	next := sample

	next.Binding = ""
	if err := store.Register(t.Context(), next); !errors.Is(err, ErrKey) {
		t.Fatal("登録情報のない相手を保存した", err)
	}
}
