package keystore

import (
	"bytes"
	"testing"
)

func TestRandomNonce(t *testing.T) {
	screen := Screen{Key: saved(t).Key, Scope: "screen"}

	first, err := screen.Seal("same")
	if err != nil {
		t.Fatal(err)
	}

	second, err := screen.Seal("same")
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(first, second) {
		t.Fatal("同じ情報の保存で暗号文が変わらない")
	}
}
