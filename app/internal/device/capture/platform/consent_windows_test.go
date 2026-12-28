//go:build windows && amd64 && cgo && physicalconsent

package platform

import (
	"context"
	"errors"
	"image"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

func TestPhysicalConsentDesktopCapture(t *testing.T) {
	logon, ok := winconsole.CurrentPhysicalLogon()
	if !ok {
		t.Fatal("ログオン済みでロックされていない物理セッションが必要です")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	count := 0
	err := StreamPhysicalConsent(ctx, logon, func(bounds image.Rectangle, frame *image.RGBA) error {
		if frame.Rect.Size() != bounds.Size() || frame.Rect.Empty() {
			t.Fatal("確認ウィンドウの寸法が一致しません")
		}
		count++
		t.Logf("確認ウィンドウの表示範囲を取得しました (%d × %d)", bounds.Dx(), bounds.Dy())
		if count == 2 {
			cancel()
		}
		return nil
	})
	if count != 2 || !errors.Is(err, context.Canceled) {
		t.Fatal("同じ確認ウィンドウの連続取得に失敗しました", err)
	}
}
