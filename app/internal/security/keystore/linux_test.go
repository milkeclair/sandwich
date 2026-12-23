//go:build linux && !android && cgo && integration

package keystore

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestSecretService(t *testing.T) {
	dir := filepath.Join(t.TempDir(), t.Name())

	key, err := Load(dir, true)
	if err != nil {
		t.Fatal(err)
	}

	again, err := Load(dir, false)
	if err != nil || !key.Equal(again) {
		t.Fatal("端末鍵の再取得に失敗")
	}
}

func TestReadMissingKey(t *testing.T) {
	dir := filepath.Join(t.TempDir(), t.Name())

	if _, err := Load(dir, false); !errors.Is(err, ErrLocked) {
		t.Fatal("保管先にない鍵を作成した")
	}

	if _, err := Load(dir, false); !errors.Is(err, ErrLocked) {
		t.Fatal("再取得時に意図しない鍵が残った")
	}
}
