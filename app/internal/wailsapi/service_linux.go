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

	if !filepath.IsAbs(directory) || directory != os.Getenv("XDG_CONFIG_HOME") || !configState(directory) {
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

	return systemd.VerifySelf(ctx)
}

func configState(dir string) bool {
	var stat unix.Stat_t

	return unix.Lstat(dir, &stat) == nil && stat.Mode&unix.S_IFMT == unix.S_IFDIR &&
		stat.Mode&0o022 == 0 && int64(stat.Uid) == int64(os.Geteuid())
}

func privateState(dir string) bool {
	var stat unix.Stat_t

	return unix.Lstat(dir, &stat) == nil && stat.Mode == unix.S_IFDIR|privateDir && int64(stat.Uid) == int64(os.Geteuid())
}

func privateDB(path string) (unix.Stat_t, bool) {
	var stat unix.Stat_t
	if unix.Lstat(path, &stat) != nil || int64(stat.Uid) != int64(os.Geteuid()) {
		return stat, false
	}

	const writable = 0o022

	return stat, stat.Mode&unix.S_IFMT == unix.S_IFREG && stat.Mode&writable == 0
}

// SQLiteはファイルが置き換わっても、開いていた古いDBから許可を読み続けられる。
func trackRegistration(path string) func() bool {
	dir := filepath.Dir(path)

	original, ok := privateDB(path)
	if !ok || !privateState(dir) || !privateState(filepath.Dir(dir)) {
		return nil
	}

	return func() bool {
		current, ok := privateDB(path)

		return ok && current.Dev == original.Dev && current.Ino == original.Ino && privateState(dir) && privateState(filepath.Dir(dir))
	}
}

type registration struct {
	origin, path string
	unlock       []byte
}

func openRegistration(ctx context.Context, source registration) (*Devices, error) {
	current := trackRegistration(source.path)
	if current == nil {
		return nil, keystore.ErrLocked
	}

	conn, err := db.OpenExisting(ctx, source.path)
	if err != nil {
		return nil, err
	}

	store := pairing.Store{DB: conn}

	sealed, err := store.Identity(ctx)
	if err != nil || sealed == nil || !current() {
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
	devices.profile.tickets.Dir = filepath.Dir(source.path)
	devices.ownership.current = current

	return devices, nil
}
