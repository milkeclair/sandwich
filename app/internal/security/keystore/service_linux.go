//go:build linux && !android

package keystore

import (
	"crypto/aes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// ServiceKey は接続先ごとに systemd が渡す署名専用の保管鍵を読む。
func ServiceKey(dir, scope string) ([]byte, error) {
	if raw, err := hex.DecodeString(scope); err != nil || len(raw) != 16 || hex.EncodeToString(raw) != scope {
		return nil, ErrLocked
	}

	if os.Geteuid() == 0 || filepath.Dir(dir) != "/run/credentials" || filepath.Clean(dir) != dir {
		return nil, ErrLocked
	}

	path := filepath.Join(dir, "sandwich-recovery-"+scope)

	descriptor, err := unix.Openat2(unix.AT_FDCWD, path, &unix.OpenHow{
		Flags:   unix.O_RDONLY | unix.O_NONBLOCK | unix.O_CLOEXEC | unix.O_NOCTTY,
		Resolve: unix.RESOLVE_NO_SYMLINKS,
	})
	if err != nil {
		return nil, ErrLocked
	}

	file := os.NewFile(uintptr(descriptor), path)
	defer func() { _ = file.Close() }()
	var owner unix.Stat_t

	var mount unix.Statfs_t
	if unix.Fstat(descriptor, &owner) != nil || !protected(owner) || unix.Fstatfs(descriptor, &mount) != nil || mount.Flags&unix.ST_RDONLY == 0 {
		return nil, ErrLocked
	}

	key := make([]byte, sha256.Size)
	if _, err := io.ReadFull(file, key); err != nil {
		clear(key)

		return nil, ErrLocked
	}

	return key, nil
}

// ServiceCredential は systemd と共有する署名専用の資格情報を導出する。
func (s Signing) ServiceCredential() ([]byte, error) {
	return storageKey(s.Root, s.scope())
}

// OpenService は端末鍵だけを復元する。個人の保管鍵を引き継ぐ旧形式は対象外。
func OpenService(key, sealed []byte) (ed25519.PrivateKey, error) {
	if len(key) != sha256.Size || sealed == nil {
		return nil, ErrLocked
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrLocked
	}

	box, err := openBox(block)
	if err != nil {
		return nil, ErrLocked
	}

	return openSeed(box, sealed)
}

// systemd は専用ユーザーにACLで読み取りを許可する場合がある。
func protected(info unix.Stat_t) bool {
	const (
		ownerOnly = unix.S_IFREG | 0o400
		withACL   = unix.S_IFREG | 0o440
	)

	return info.Uid == 0 && (info.Mode == ownerOnly || info.Mode == withACL) && info.Size == sha256.Size
}
