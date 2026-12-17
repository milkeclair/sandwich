//go:build linux && !android && cgo && integration

package platform

import "testing"

func TestVirtualScreen(t *testing.T) {
	screens := Screens()
	if len(screens) != 1 {
		t.Fatal(screens)
	}
	frame := Frame(screens[0])
	if frame == nil || frame.Bounds().Size() != screens[0].Bounds.Size() {
		t.Fatal("画面取得失敗")
	}
}
