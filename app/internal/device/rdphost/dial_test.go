//go:build windows

package rdphost

import (
	"context"
	"errors"
	"testing"
)

func TestLocalEndpoint(t *testing.T) {
	if endpoint() != "127.0.0.1:3389" {
		t.Fatal("接続先は自分自身の既定ポートに限定します")
	}
}

func TestComputerName(t *testing.T) {
	name, err := computerName()
	if err != nil || name == "" {
		t.Fatal("証明書の照合名を取得できません", err)
	}
}

func TestCancelledDial(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancel()

	conn, name, err := Dial(ctx)
	if conn != nil {
		_ = conn.Close()
		t.Fatal("中止後に通信を開始しました")
	}

	if name != "" || !errors.Is(err, context.Canceled) {
		t.Fatal("中止した要求に応答しました", err)
	}
}
