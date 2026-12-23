package pairing

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestConcurrentGrant(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.db")
	first := open(t, path)
	second := open(t, path)
	ctx := t.Context()
	device := another(t, first)

	if err := first.SetReceiver(ctx, Reception{Sealed: nil, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	entries, err := first.List(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := second.SetRecovery(ctx, Grants{Sealed: nil, Previous: nil, Selected: []Device{device}}); err != nil {
		t.Fatal(err)
	}

	change := Grants{Sealed: nil, Previous: Granted(entries), Selected: nil}
	if err := first.SetRecovery(ctx, change); !errors.Is(err, ErrKey) {
		t.Fatal("古い一覧で別の接続から追加された許可を削除できました", err)
	}
}
