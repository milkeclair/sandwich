package wailsapi

import (
	"crypto/ed25519"
	"errors"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
)

func TestUnopened(t *testing.T) {
	d := NewDevices("https://desk.example.org/")
	if _, err := d.Cached(); !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("更新確認で端末鍵を開きました")
	}
}

func TestCached(t *testing.T) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	d := Devices{dir: t.TempDir(), key: key}
	defer d.Close()
	if err := (keystore.Tickets{Dir: d.dir, Key: d.key}).Write("sample"); err != nil {
		t.Fatal(err)
	}
	if got, err := d.Cached(); err != nil || got != "sample" {
		t.Fatal("保存済み認証を利用できません")
	}
}

func TestClosed(t *testing.T) {
	d := NewDevices("https://desk.example.org/")
	d.Close()
	if _, err := d.Cached(); !errors.Is(err, keystore.ErrLocked) {
		t.Fatal("設定変更後の端末鍵を利用できました")
	}
}
