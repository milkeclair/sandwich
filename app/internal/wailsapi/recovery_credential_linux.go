//go:build linux && !android

package wailsapi

import (
	"context"
	"io"
	"path/filepath"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
)

// RecoveryCredential は現在の登録を開き、署名専用の資格情報だけを導入先へ渡す。
func RecoveryCredential(ctx context.Context, origin string, out io.Writer) (string, error) {
	path, err := devicePath(origin)
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(path)
	name := "sandwich-recovery-" + filepath.Base(dir)
	if out == nil {
		return name, nil
	}

	if trackRegistration(path) == nil {
		return "", keystore.ErrLocked
	}

	devices := NewDevices(origin)
	defer devices.Close()

	if err := devices.load(ctx, existingOnly); err != nil {
		return "", err
	}

	if devices.profile.store.DB == nil || devices.profile.sealed == nil {
		return "", keystore.ErrLocked
	}

	allowed, err := devices.profile.store.Standby(ctx, devices.profile.sealed)
	if err != nil || !allowed {
		return "", keystore.ErrLocked
	}

	signing := keystore.Signing{Dir: dir, Root: devices.profile.tickets.Key}
	key, err := signing.ServiceCredential()
	if err != nil {
		return "", err
	}
	defer clear(key)

	size, err := out.Write(key)
	if err == nil && size != len(key) {
		err = io.ErrShortWrite
	}

	return name, err
}
