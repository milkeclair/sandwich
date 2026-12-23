//go:build linux && !android && cgo

package portal

import (
	"context"
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestManualSelection(t *testing.T) {
	opts := Selection{Token: "old"}.sources()
	if opts["persist_mode"].Value() != nil || opts["restore_token"].Value() != nil {
		t.Fatal("手動許可で復元を要求した")
	}
}

func TestFirstSelection(t *testing.T) {
	selection := Selection{Save: func(context.Context, string) error { return nil }}

	opts := selection.sources()
	if opts["persist_mode"].Value() != uint32(2) || opts["restore_token"].Value() != nil {
		t.Fatal("初回の選択条件が違う")
	}
}

func TestRestoreSelection(t *testing.T) {
	selection := Selection{Token: "old", Save: func(context.Context, string) error { return nil }}
	if selection.sources()["restore_token"].Value() != "old" {
		t.Fatal("復元を要求しなかった")
	}
}

func TestNewGrant(t *testing.T) {
	var saved string
	selection := Selection{Token: "old", Save: func(_ context.Context, value string) error { saved = value; return nil }}

	granted := options{"restore_token": dbus.MakeVariant("new")}
	if !selection.remember(t.Context(), granted) || saved != "new" {
		t.Fatal("更新された許可を保存できない")
	}
}

func TestNoGrant(t *testing.T) {
	selection := Selection{Token: "old", Save: func(context.Context, string) error { t.Fatal("以前の許可を再保存した"); return nil }}
	if !selection.remember(t.Context(), options{}) {
		t.Fatal("今回だけの許可が失敗した")
	}
}
