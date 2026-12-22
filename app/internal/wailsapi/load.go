package wailsapi

import (
	"context"
	"crypto/ed25519"
	"os"
	"path/filepath"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func (d *Devices) open() error {
	return d.load(context.Background(), allowCreate)
}

type loadMode uint8

const (
	existingOnly loadMode = iota
	allowCreate
)

func (d *Devices) load(ctx context.Context, mode loadMode) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if d.closed {
		return keystore.ErrLocked
	}

	if d.profile.store.DB != nil {
		return nil
	}

	path, err := devicePath(d.profile.origin)
	if err != nil {
		return err
	}

	create, err := missing(path)
	if err != nil || (create && mode != allowCreate) {
		return err
	}

	return d.connect(ctx, storePath{path: path, create: create})
}

type storePath struct {
	path   string
	create bool
}

func (source storePath) key() (ed25519.PrivateKey, error) {
	dir := filepath.Dir(source.path)
	if source.create {
		if err := os.MkdirAll(dir, privateDir); err != nil {
			return nil, err
		}
	}

	return keystore.Load(dir, source.create)
}

func (d *Devices) connect(ctx context.Context, source storePath) error {
	key, err := source.key()
	if err != nil {
		return err
	}

	// OSの鍵利用確認にかかる時間をDBの制限時間に含めない。
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()

	open := db.OpenExisting
	if source.create {
		open = db.Open
	}

	conn, err := open(ctx, source.path)
	if err != nil {
		clear(key)

		return err
	}

	store := pairing.Store{DB: conn}
	if err = d.restore(ctx, store, keystore.Tickets{Dir: filepath.Dir(source.path), Key: key}); err != nil {
		clear(key)
		_ = conn.Close()

		return err
	}

	return nil
}
