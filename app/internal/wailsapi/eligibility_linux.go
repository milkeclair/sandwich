//go:build linux && !android

package wailsapi

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

// Eligibility は所有者照合用の読み取り専用の登録。署名鍵を復元せず、受付も占有しない。
type Eligibility struct {
	store   pairing.Store
	sealed  []byte
	current func() bool
}

func OpenEligibility(ctx context.Context, origin string) (*Eligibility, error) {
	path, err := devicePath(origin)
	if err != nil {
		return nil, err
	}

	current := trackRegistration(path)
	if current == nil {
		return nil, keystore.ErrLocked
	}

	conn, err := db.ReadOnly(ctx, path)
	if err != nil {
		return nil, err
	}

	store := pairing.Store{DB: conn}

	sealed, err := store.Identity(ctx)
	if err != nil || sealed == nil || !current() {
		_ = conn.Close()

		return nil, keystore.ErrLocked
	}

	return &Eligibility{store: store, sealed: sealed, current: current}, nil
}

func (e *Eligibility) Check(ctx context.Context) error {
	enabled, err := e.store.Standby(ctx, e.sealed)
	if err != nil {
		return err
	}

	if !enabled || !e.current() {
		return signaling.ErrRegistration
	}

	return ctx.Err()
}

func (e *Eligibility) Close() error { return e.store.DB.Close() }
