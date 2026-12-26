package db

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"
	"net/url"
	"path/filepath"

	migrationset "github.com/milkeclair/sandwich/app/internal/db/migrations"

	// database/sql に sqlite3 ドライバーを登録する。
	_ "github.com/mattn/go-sqlite3"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Open はSQLiteの移行に失敗した場合は接続を返しません。
func Open(ctx context.Context, path string) (*sql.DB, error) {
	return open(ctx, path, "rwc")
}

// OpenExisting は鍵の読み込み中にDBが消えた場合も、新しいDBを作らない。
func OpenExisting(ctx context.Context, path string) (*sql.DB, error) {
	return open(ctx, path, "rw")
}

func open(ctx context.Context, path, mode string) (*sql.DB, error) {
	path = filepath.ToSlash(path)
	if filepath.VolumeName(path) != "" {
		path = "/" + path
	}

	uri := url.URL{Scheme: "file", Path: path, RawQuery: "mode=" + mode + "&_busy_timeout=2500&_secure_delete=on"}

	conn, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, err
	}

	conn.SetMaxOpenConns(1)

	if mode == "ro" {
		err = conn.PingContext(ctx)
	} else {
		err = migrate(ctx, conn)
	}

	if err != nil {
		_ = conn.Close()

		return nil, err
	}

	return conn, nil
}

func migrate(ctx context.Context, conn *sql.DB) error {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, files, goose.WithGoMigrations(migrationset.LetterID()))
	if err != nil {
		return err
	}

	_, err = provider.Up(ctx)

	return err
}
