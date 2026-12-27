//go:build windows && amd64 && cgo && physicalsignin

package platform

import (
	"context"
	"errors"
	"image"
	"runtime"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

// TestPhysicalSignInDesktopCapture は、検証機のサインイン待ちで明示実行する。
// ピクセルはメモリ上でのみ検査し、画面の保存や接続受付は行わない。
func TestPhysicalSignInDesktopCapture(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !winconsole.OnPhysicalSignInDesktop() {
		t.Fatal("ローカルシステムが物理コンソールのサインイン待ち画面にいる必要があります")
	}
	screens := Screens()
	if len(screens) == 0 {
		t.Fatal("物理コンソールに画面がありません")
	}

	const samples = 2
	seen := make(map[capture.Display]int, len(screens))
	for _, screen := range screens {
		seen[screen] = 0
	}
	remaining := len(screens)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	err := StreamPhysicalSignIn(ctx, func(screen capture.Display, frame *image.RGBA) error {
		count, found := seen[screen]
		if !found || frame.Rect.Size() != screen.Bounds.Size() {
			t.Fatal("取得中に画面構成が変更されました")
		}
		seen[screen] = count + 1
		if count+1 == samples {
			remaining--
			if remaining == 0 {
				cancel()
			}
		}
		return nil
	})
	if remaining != 0 || !errors.Is(err, context.Canceled) {
		t.Fatal("すべての画面を連続取得できませんでした", err)
	}
	for i, screen := range screens {
		size := screen.Bounds.Size()
		t.Logf("物理コンソールの画面 %d を %d 回取得しました (%d × %d)", i+1, seen[screen], size.X, size.Y)
	}
}
