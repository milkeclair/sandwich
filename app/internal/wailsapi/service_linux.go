//go:build linux && !android

package wailsapi

import (
	"context"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// OpenStandby はサービスの保管場所と鍵を対で扱う。片方が欠けても個人の登録で待ち受けない。
func OpenStandby(ctx context.Context, origin string) (*Devices, error) {
	credentials, hasKey := os.LookupEnv("CREDENTIALS_DIRECTORY")
	state, hasState := os.LookupEnv("STATE_DIRECTORY")
	if !hasKey && !hasState {
		return NewDevices(origin), nil
	}
	if !filepath.IsAbs(state) || state != os.Getenv("XDG_CONFIG_HOME") || !privateState(state) {
		return nil, keystore.ErrLocked
	}
	root, err := keystore.ServiceKey(credentials)
	if err != nil {
		return nil, err
	}
	defer clear(root)
	path, err := devicePath(origin)
	if err != nil {
		return nil, err
	}
	return openRegistration(ctx, origin, path, root)
}

func privateState(dir string) bool {
	var stat unix.Stat_t
	return unix.Lstat(dir, &stat) == nil && stat.Mode == unix.S_IFDIR|privateDir && stat.Uid == uint32(os.Geteuid())
}

func privateDB(path string) bool {
	var stat unix.Stat_t
	if unix.Lstat(path, &stat) != nil || stat.Uid != uint32(os.Geteuid()) {
		return false
	}
	const writable = 0o022
	return stat.Mode&unix.S_IFMT == unix.S_IFREG && stat.Mode&writable == 0
}

func openRegistration(ctx context.Context, origin, path string, root []byte) (*Devices, error) {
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
	signing := keystore.Signing{Dir: dir, Root: root}
	key, err := signing.Open(sealed)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	devices := NewDevices(origin)
	devices.store, devices.sealed, devices.key = store, sealed, key
	devices.tickets.Dir = dir
	return devices, nil
}
