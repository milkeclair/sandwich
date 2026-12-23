package keystore

import (
	"bytes"
	"errors"
	"testing"
)

func TestSigningRestart(t *testing.T) {
	vault := saved(t)
	keys := Signing{Dir: vault.Dir, Root: vault.Key}

	key, sealed, err := keys.Generate()
	if err != nil {
		t.Fatal(err)
	}

	reopened, err := keys.Open(sealed)
	if err != nil || !key.Equal(reopened) || key.Equal(vault.Key) || bytes.Contains(sealed, key.Seed()) {
		t.Fatal("独立した署名鍵を保護して復元できない", err)
	}
}

func TestLegacySigning(t *testing.T) {
	vault := saved(t)
	keys := Signing{Dir: vault.Dir, Root: vault.Key}

	key, err := keys.Open(nil)
	if err != nil || !key.Equal(vault.Key) {
		t.Fatal("既存の端末鍵が変わった", err)
	}

	clear(key)

	if token, err := vault.Read(); err != nil || token != "sample-access-credential" {
		t.Fatal("旧署名鍵を消去した後に本人確認を再利用できない", err)
	}
}

func TestCorruptSigning(t *testing.T) {
	vault := saved(t)
	keys := Signing{Dir: vault.Dir, Root: vault.Key}

	_, sealed, err := keys.Generate()
	if err != nil {
		t.Fatal(err)
	}

	sealed[0] ^= 1
	if key, err := keys.Open(sealed); !errors.Is(err, ErrLocked) || key != nil {
		t.Fatal("破損した署名鍵を受理した")
	}
}

func TestOtherEndpoint(t *testing.T) {
	vault := saved(t)
	keys := Signing{Dir: vault.Dir, Root: vault.Key}

	_, sealed, err := keys.Generate()
	if err != nil {
		t.Fatal(err)
	}

	keys.Dir = "other"
	if _, err := keys.Open(sealed); !errors.Is(err, ErrLocked) {
		t.Fatal("別の接続先で署名鍵を復元した")
	}
}
