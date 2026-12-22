// Package migrations は SQL だけでは表現できないデータ移行を定義します。
package migrations

import (
	"context"
	"database/sql"

	"github.com/milkeclair/sandwich/app/internal/security/deviceid"
	"github.com/pressly/goose/v3"
)

// LetterID は公開鍵と承認設定を維持したまま接続先を更新します。
func LetterID() *goose.Migration {
	const version = 3

	return goose.NewGoMigration(version, &goose.GoFunc{RunTx: convert}, nil)
}

func convert(ctx context.Context, transaction *sql.Tx) error {
	_, err := transaction.ExecContext(ctx, `CREATE TABLE next_devices (
 id TEXT PRIMARY KEY NOT NULL CHECK(length(id) = 14),
 public_key BLOB NOT NULL UNIQUE CHECK(length(public_key) = 32),
 automatic INTEGER NOT NULL DEFAULT 0 CHECK(automatic IN (0,1))
 )`)
	if err != nil {
		return err
	}

	if err = copyDevices(ctx, transaction); err != nil {
		return err
	}

	_, err = transaction.ExecContext(ctx, "DROP TABLE devices; ALTER TABLE next_devices RENAME TO devices;")

	return err
}

func copyDevices(ctx context.Context, transaction *sql.Tx) error {
	rows, err := transaction.QueryContext(ctx, "SELECT public_key, automatic FROM devices")
	if err != nil {
		return err
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var key []byte

		var automatic bool
		if err = rows.Scan(&key, &automatic); err != nil {
			return err
		}

		if _, err = transaction.ExecContext(ctx, "INSERT INTO next_devices(id, public_key, automatic) VALUES(?, ?, ?)", deviceid.FromKey(key), key, automatic); err != nil {
			return err
		}
	}

	return rows.Err()
}
