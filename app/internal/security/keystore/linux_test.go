//go:build linux && !android && cgo && integration

package keystore

import "testing"

func TestSecretService(t *testing.T) {
	dir := t.TempDir()
	key, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Load(dir)
	if err != nil || !key.Equal(again) {
		t.Fatal("端末鍵の再取得に失敗")
	}
}
