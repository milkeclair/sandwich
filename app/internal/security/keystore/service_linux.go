//go:build linux && !android

package keystore

import (
	"crypto/ed25519"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// ServiceKey はシステムサービス専用の読み取り専用領域から復旧用の保管鍵を読む。
func ServiceKey(dir string) (ed25519.PrivateKey, error) {
	if os.Geteuid() == 0 || filepath.Dir(dir) != "/run/credentials" || filepath.Clean(dir) != dir {
		return nil, ErrLocked
	}
	path := filepath.Join(dir, "sandwich-recovery")
	fd, err := unix.Openat2(unix.AT_FDCWD, path, &unix.OpenHow{
		Flags:   unix.O_RDONLY | unix.O_NONBLOCK | unix.O_CLOEXEC | unix.O_NOCTTY,
		Resolve: unix.RESOLVE_NO_SYMLINKS,
	})
	if err != nil {
		return nil, ErrLocked
	}
	file := os.NewFile(uintptr(fd), path)
	defer func() { _ = file.Close() }()
	var owner unix.Stat_t
	var mount unix.Statfs_t
	if unix.Fstat(fd, &owner) != nil || !protected(owner) || unix.Fstatfs(fd, &mount) != nil || mount.Flags&unix.ST_RDONLY == 0 {
		return nil, ErrLocked
	}
	var seed [ed25519.SeedSize]byte
	defer clear(seed[:])
	if _, err := io.ReadFull(file, seed[:]); err != nil {
		return nil, ErrLocked
	}
	return ed25519.NewKeyFromSeed(seed[:]), nil
}

// systemd は専用ユーザーにACLで読み取りを許可する場合がある。
func protected(info unix.Stat_t) bool {
	const (
		ownerOnly = unix.S_IFREG | 0o400
		withACL   = unix.S_IFREG | 0o440
	)
	return info.Uid == 0 && (info.Mode == ownerOnly || info.Mode == withACL) && info.Size == ed25519.SeedSize
}
