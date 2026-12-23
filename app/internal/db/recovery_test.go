package db

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	migrationset "github.com/milkeclair/sandwich/app/internal/db/migrations"
	"github.com/pressly/goose/v3"
)

func TestRecoveryMigration(t *testing.T) {
	ctx := t.Context()
	file := filepath.Join(t.TempDir(), "devices.db")

	conn, err := Open(ctx, file)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	rollbackRecovery(t, conn)

	if _, err = conn.ExecContext(ctx, "INSERT INTO devices(id, public_key, automatic, binding) VALUES('GGGJ-HMMQ-TJGC',zeroblob(32),1, lower(hex(zeroblob(32))))"); err != nil {
		t.Fatal(err)
	}

	if err = migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}

	var automatic, recovery bool

	err = conn.QueryRowContext(ctx, "SELECT automatic, recovery FROM devices").Scan(&automatic, &recovery)
	if err != nil || !automatic || recovery {
		t.Fatal("既存の自動許可を通常共有のみに維持できません", err)
	}
}

func rollbackRecovery(t *testing.T, conn *sql.DB) {
	t.Helper()

	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, files, goose.WithGoMigrations(migrationset.LetterID()))
	if err != nil {
		t.Fatal(err)
	}

	if _, err = provider.DownTo(t.Context(), 8); err != nil {
		t.Fatal(err)
	}
}
