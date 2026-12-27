//go:build windows && amd64 && cgo && physicalconsent

package platform

import (
	"runtime"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

func TestPhysicalConsentDesktopCapture(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	logon, ok := winconsole.CurrentPhysicalLogon()
	if !ok {
		t.Fatal("ログオン済みでロックされていない物理セッションが必要です")
	}

	consent, err := winconsole.OpenConsentDesktop(logon)
	if err != nil {
		t.Fatal("Windows の UAC 確認ウィンドウを照合できません", err)
	}
	defer consent.Close()

	screens := Screens()
	if len(screens) == 0 {
		t.Fatal("物理コンソールに画面がありません")
	}
	for i, screen := range screens {
		if !consent.Active() {
			t.Fatal("取得前に確認ウィンドウを離れました")
		}

		var desktop Desktop
		size := screen.Bounds.Size()
		frame := desktop.BGRA(screen, size)
		desktop.Close()
		if frame == nil {
			t.Fatalf("画面 %d を DXGI で取得できません", i+1)
		}
		clear(frame.Pix)
		if !consent.Active() {
			t.Fatal("取得中に確認ウィンドウを離れました")
		}
		if frame.Rect.Size() != size {
			t.Fatalf("画面 %d の寸法が一致しません", i+1)
		}
		t.Logf("確認ウィンドウが前面の画面 %d を取得しました (%d × %d)", i+1, size.X, size.Y)
	}
}
