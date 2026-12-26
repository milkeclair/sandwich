//go:build linux && !android

package db

import (
	"context"
	"database/sql"
)

// ReadOnly は検査中に登録DBの作成やマイグレーションを行わない。
func ReadOnly(ctx context.Context, path string) (*sql.DB, error) {
	return open(ctx, path, "ro")
}
