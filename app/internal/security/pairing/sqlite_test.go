package pairing

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/db"
)

func open(t *testing.T, path string) Store {
	t.Helper()

	conn, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})

	return Store{conn}
}

var sample = Device{Binding: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaabbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", ID: "CBTR-DBQT-MBFE", Key: "11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo"}

func TestRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "端末.db")

	store := open(t, path)
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if err := store.DB.Close(); err != nil {
		t.Fatal(err)
	}

	saved, err := open(t, path).List(t.Context())
	if err != nil || len(saved) != 1 || saved[0].Device != sample {
		t.Fatal(saved, err)
	}
}

func TestReplacement(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	if _, err := store.DB.ExecContext(t.Context(), register, sample.ID, make([]byte, 32), sample.Binding); err != nil {
		t.Fatal(err)
	}

	if !errors.Is(store.Register(t.Context(), sample), ErrKey) {
		t.Fatal("鍵が上書きされた")
	}
}

func TestRevoke(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if err := store.Revoke(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	ok, err := store.Known(t.Context(), sample)
	if ok || err != nil {
		t.Fatal(ok, err)
	}
}

func TestDefaultApproval(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "test.db"))
	if err := s.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if ok, err := s.Automatic(t.Context(), sample); ok || err != nil {
		t.Fatal("初回登録で自動許可")
	}
}

func TestApprovalKey(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), Approval{Device: sample, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	other := sample

	other.Key = "BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if ok, err := store.Automatic(t.Context(), other); ok || err != nil {
		t.Fatal("別の鍵に許可が引き継がれた")
	}
}

func TestForgotten(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), Approval{Device: sample, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.Revoke(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if ok, err := store.Automatic(t.Context(), sample); ok || err != nil {
		t.Fatal("再登録で自動許可が復活")
	}
}

func TestUnknownID(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	other := sample

	other.ID = "PQRT-ABCD-EFGH"
	if _, err := store.Known(t.Context(), other); !errors.Is(err, ErrKey) {
		t.Fatal("初回の照合で公開鍵と異なる端末IDを受理")
	}
}

func TestRegisterMismatch(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "test.db"))
	other := sample

	other.ID = "PQRT-ABCD-EFGH"
	if err := store.Register(t.Context(), other); !errors.Is(err, ErrKey) {
		t.Fatal("公開鍵と異なる端末IDを登録")
	}

	devices, err := store.List(t.Context())
	if err != nil || len(devices) != 0 {
		t.Fatal(devices, err)
	}
}
