//go:build !android

package receiver

import (
	"context"
	"path/filepath"
	"testing"
)

func TestHandoffUnverified(t *testing.T) {
	var host Host
	host.Configure(Config{
		File: filepath.Join(t.TempDir(), "endpoint"), Origin: origin,
		Handoff: func(context.Context) error {
			t.Fatal("端末を照合していない接続でコンソールを変更しました")

			return nil
		},
	})
	defer host.Close()

	if host.Session.Handoff == nil {
		t.Fatal("準備用の通常共有に引き継ぎが設定されていません")
	}

	if err := host.Session.Handoff(t.Context(), "unverified"); err == nil {
		t.Fatal("未照合の要求で引き継ぎできました")
	}
}
