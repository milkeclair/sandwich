//go:build windows && amd64 && cgo && physicalsignin

package platform

import (
	"runtime"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

// TestPhysicalSignInDesktopCapture は、検証機のサインイン待ちで明示実行する。
// ピクセルはメモリ上でのみ検査し、画面の保存や接続受付は行わない。
func TestPhysicalSignInDesktopCapture(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !winconsole.OnPhysicalWinlogonDesktop() || rdphost.Console() != nil {
		t.Fatal("ローカルシステムが物理コンソールのサインイン待ち画面にいる必要があります")
	}
	screens := Screens()
	if len(screens) == 0 {
		t.Fatal("物理コンソールに画面がありません")
	}

	for i, screen := range screens {
		if !winconsole.OnPhysicalWinlogonDesktop() || rdphost.Console() != nil {
			t.Fatal("取得前にサインイン画面を離れました")
		}
		var desktop Desktop
		size := screen.Bounds.Size()
		frame := desktop.BGRA(screen, size)
		desktop.Close()
		if frame == nil {
			t.Fatalf("画面 %d を DXGI で取得できません", i+1)
		}
		clear(frame.Pix)
		if !winconsole.OnPhysicalWinlogonDesktop() || rdphost.Console() != nil {
			t.Fatal("取得中にサインイン画面を離れました")
		}
		if frame.Rect.Size() != size {
			t.Fatalf("画面 %d の寸法が一致しません", i+1)
		}
		t.Logf("物理コンソールの画面 %d を取得しました (%d × %d)", i+1, size.X, size.Y)
	}
}
