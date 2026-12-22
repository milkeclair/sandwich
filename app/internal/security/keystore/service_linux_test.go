//go:build linux && !android

package keystore

import (
	"crypto/ed25519"
	"errors"
	"testing"

	"golang.org/x/sys/unix"
)

func TestCredentialDirectory(t *testing.T) {
	if key, err := ServiceKey(t.TempDir()); key != nil || !errors.Is(err, ErrLocked) {
		t.Fatal("通常のディレクトリをサービスの鍵保管先として扱いました", err)
	}
}

func TestCredentialACL(t *testing.T) {
	if !protected(unix.Stat_t{Mode: unix.S_IFREG | 0o440, Size: ed25519.SeedSize}) {
		t.Fatal("systemdがACLで読み取りを許可した鍵を扱えません")
	}
}

func TestCredentialOwner(t *testing.T) {
	if protected(unix.Stat_t{Uid: 1000, Mode: unix.S_IFREG | 0o400, Size: ed25519.SeedSize}) {
		t.Fatal("一般ユーザー所有のファイルを受け付けました")
	}
}

func TestPublicCredential(t *testing.T) {
	if protected(unix.Stat_t{Mode: unix.S_IFREG | 0o444, Size: ed25519.SeedSize}) {
		t.Fatal("他ユーザーも読めるファイルを受け付けました")
	}
}

func TestCredentialLength(t *testing.T) {
	if protected(unix.Stat_t{Mode: unix.S_IFREG | 0o400, Size: ed25519.SeedSize + 1}) {
		t.Fatal("余分なデータを含む鍵を受け付けました")
	}
}
