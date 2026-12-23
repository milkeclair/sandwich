//go:build freerdp && cgo

package rdp

import (
	"errors"
	"testing"
)

func TestStrict(t *testing.T) {
	client, err := New("pc.example")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if !client.strict() {
		t.Fatal("認証設定が保持されていません")
	}
}

func TestSeparate(t *testing.T) {
	first, err := New("pc.example")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()

	second, err := New("pc.example")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()

	if first.instance.context.settings == second.instance.context.settings {
		t.Fatal("別の接続に認証状態を共有しました")
	}
}

func TestClose(t *testing.T) {
	client, err := New("pc.example")
	if err != nil {
		t.Fatal(err)
	}

	client.Close()
	client.Close()

	if client.instance != nil {
		t.Fatal("接続状態が残っています")
	}
}

func TestTruncatedHost(t *testing.T) {
	if _, err := New("pc.example\x00.invalid"); !errors.Is(err, ErrHost) {
		t.Fatal(err)
	}
}
