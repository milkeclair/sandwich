//go:build linux && !android

package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspectMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	if conn, err := ReadOnly(t.Context(), path); err == nil {
		_ = conn.Close()
		t.Fatal("検査で未登録のDBを作成しました")
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestInspectWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.db")

	conn, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}

	view, err := ReadOnly(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = view.Close() }()

	if _, err := view.ExecContext(t.Context(), "CREATE TABLE unexpected(id INTEGER)"); err == nil {
		t.Fatal("検査用の接続でDBを書き換えられました")
	}
}
