package pairing

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPeerName(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "names.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	if err := store.SavePeerName(t.Context(), Label{Device: sample, Name: "書斎PC"}); err != nil {
		t.Fatal(err)
	}

	entries, err := store.List(t.Context())
	if err != nil || len(entries) != 1 || entries[0].Name != "書斎PC" {
		t.Fatal(entries, err)
	}
}

func TestOldName(t *testing.T) {
	store := open(t, filepath.Join(t.TempDir(), "names.db"))
	if err := store.Register(t.Context(), sample); err != nil {
		t.Fatal(err)
	}

	old := sample

	old.Binding = strings.Repeat("f", 64)
	if err := store.SavePeerName(t.Context(), Label{Device: old, Name: "別端末"}); err != nil {
		t.Fatal(err)
	}

	entries, err := store.List(t.Context())
	if err != nil || len(entries) != 1 || entries[0].Name != "" {
		t.Fatal("古い登録名を反映した")
	}
}
