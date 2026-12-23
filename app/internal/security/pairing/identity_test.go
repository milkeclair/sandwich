package pairing

import (
	"bytes"
	"errors"
	"testing"
)

func TestRotateIdentity(t *testing.T) {
	store := approved(t)
	ctx := t.Context()

	sealed := bytes.Repeat([]byte{1}, 60)
	if err := store.ReplaceIdentity(ctx, nil, sealed); err != nil {
		t.Fatal(err)
	}

	rows, err := store.List(ctx)
	if err != nil || len(rows) != 1 || rows[0].ID != sample.ID || rows[0].Automatic || rows[0].Binding != "" {
		t.Fatal("接続先を維持したまま照合と自動許可を解除できない", err)
	}
}

func TestStaleIdentity(t *testing.T) {
	store := approved(t)
	ctx := t.Context()

	sealed := bytes.Repeat([]byte{1}, 60)
	if err := store.ReplaceIdentity(ctx, nil, sealed); err != nil {
		t.Fatal(err)
	}

	if err := store.ReplaceIdentity(ctx, nil, make([]byte, 60)); !errors.Is(err, ErrKey) {
		t.Fatal("古い鍵から変更できた", err)
	}
}

func TestFailedReset(t *testing.T) {
	store := approved(t)

	ctx := t.Context()
	if _, err := store.DB.ExecContext(ctx, "CREATE TRIGGER refuse BEFORE UPDATE ON devices BEGIN SELECT RAISE(ABORT,'test'); END"); err != nil {
		t.Fatal(err)
	}

	if err := store.ReplaceIdentity(ctx, nil, make([]byte, 60)); err == nil {
		t.Fatal("許可が残ったまま更新できた")
	}

	if got, err := store.Identity(ctx); err != nil || got != nil {
		t.Fatal("署名鍵だけが変わった", err)
	}
}
