//go:build linux && !android

package wailsapi

import (
	"context"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/device/systemd"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// standbyDevices はサービスの保管場所と鍵を対で扱う。片方が欠けても個人の登録で待ち受けない。
func standbyDevices(ctx context.Context, origin string) (*Devices, error) {
	credentials, hasKey := os.LookupEnv("CREDENTIALS_DIRECTORY")

	directory, hasState := os.LookupEnv("STATE_DIRECTORY")
	if !hasKey && !hasState {
		return NewDevices(origin), nil
	}

	if !filepath.IsAbs(directory) || directory != os.Getenv("XDG_CONFIG_HOME") || !privateState(directory) {
		return nil, keystore.ErrLocked
	}

	path, err := devicePath(origin)
	if err != nil {
		return nil, err
	}

	if err := verifyReceiver(ctx); err != nil {
		return nil, keystore.ErrLocked
	}

	key, err := keystore.ServiceKey(credentials, filepath.Base(filepath.Dir(path)))
	if err != nil {
		return nil, err
	}
	defer clear(key)

	return openRegistration(ctx, registration{origin: origin, path: path, unlock: key})
}

// 同じアカウントの別サービスや子プロセスにも保管場所が見える場合がある。
func verifyReceiver(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, storeTimeout)
	defer cancel()

	pid := os.Getpid()

	descriptor, err := unix.PidfdOpen(pid, 0)
	if err != nil {
		return err
	}

	defer func() { _ = unix.Close(descriptor) }()

	caller := systemd.Process{PID: pid, UID: os.Geteuid(), Descriptor: descriptor}

	return caller.VerifyReceiver(ctx)
}

func privateState(dir string) bool {
	var stat unix.Stat_t

	return unix.Lstat(dir, &stat) == nil && stat.Mode == unix.S_IFDIR|privateDir && int64(stat.Uid) == int64(os.Geteuid())
}

func privateDB(path string) bool {
	var stat unix.Stat_t
	if unix.Lstat(path, &stat) != nil || int64(stat.Uid) != int64(os.Geteuid()) {
		return false
	}

	const writable = 0o022

	return stat.Mode&unix.S_IFMT == unix.S_IFREG && stat.Mode&writable == 0
}

type registration struct {
	origin, path string
	unlock       []byte
}

func openRegistration(ctx context.Context, source registration) (*Devices, error) {
	path := source.path

	dir := filepath.Dir(path)
	if !privateDB(path) || !privateState(dir) || !privateState(filepath.Dir(dir)) {
		return nil, keystore.ErrLocked
	}

	conn, err := db.OpenExisting(ctx, path)
	if err != nil {
		return nil, err
	}

	store := pairing.Store{DB: conn}

	sealed, err := store.Identity(ctx)
	if err != nil || sealed == nil {
		_ = conn.Close()

		return nil, keystore.ErrLocked
	}

	key, err := keystore.OpenService(source.unlock, sealed)
	if err != nil {
		_ = conn.Close()

		return nil, err
	}

	devices := NewDevices(source.origin)
	devices.profile.store, devices.profile.sealed, devices.profile.key = store, sealed, key
	devices.profile.tickets.Dir = dir

	return devices, nil
}
