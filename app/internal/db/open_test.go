package db

import (
	"database/sql"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestApprovalMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.db")

	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, files)
	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	if _, err = provider.UpTo(ctx, 1); err != nil {
		t.Fatal(err)
	}

	if _, err = conn.ExecContext(ctx, "INSERT INTO devices(id, public_key) VALUES('918123181', zeroblob(32))"); err != nil {
		t.Fatal(err)
	}

	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}

	upgraded, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = upgraded.Close() }()
	var automatic bool

	err = upgraded.QueryRowContext(ctx, "SELECT automatic FROM devices WHERE id='GGGJ-HMMQ-TJGC' AND public_key=zeroblob(32)").Scan(&automatic)
	if err != nil || automatic {
		t.Fatal("移行時に登録が失われたか自動許可された", err)
	}
}

func TestAutomaticMigration(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "devices.db")

	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, files)
	if err != nil {
		t.Fatal(err)
	}

	if _, err = provider.UpTo(ctx, 2); err != nil {
		t.Fatal(err)
	}

	if _, err = conn.ExecContext(ctx, "INSERT INTO devices(id, public_key, automatic) VALUES('918123181',zeroblob(32),1)"); err != nil {
		t.Fatal(err)
	}

	if err = migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}

	var automatic bool

	err = conn.QueryRowContext(ctx, "SELECT automatic FROM devices WHERE id='GGGJ-HMMQ-TJGC' AND public_key=zeroblob(32)").Scan(&automatic)
	if err != nil || automatic {
		t.Fatal("登録識別子のない旧端末に自動許可が残った", err)
	}
}

func TestMissingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.db")

	conn, err := OpenExisting(t.Context(), path)
	if err == nil {
		_ = conn.Close()
		t.Fatal("復旧時に存在しないDBを新規作成した")
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("空のDBが残った", err)
	}
}
