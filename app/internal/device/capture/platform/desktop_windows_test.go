//go:build windows && amd64 && cgo && displaytest

package platform

import (
	"image"
	"testing"
	"time"
)

func TestDesktopPixels(t *testing.T) {
	screens := Screens()
	if len(screens) == 0 {
		t.Fatal("画面なし")
	}
	var desktop Desktop
	defer desktop.Close()
	for i, screen := range screens {
		size := screen.Bounds.Size()
		frame := desktop.BGRA(screen, size)
		if frame == nil || frame.Rect.Size() != size {
			t.Fatal("原寸を取得できません", i)
		}
		small := size.Div(2)
		frame = desktop.BGRA(screen, small)
		if frame == nil || frame.Rect.Size() != small {
			t.Fatal("縮小できません", i)
		}
		t.Logf("monitor %d %v -> %v", i, size, small)
	}
}

func TestDesktopAV1(t *testing.T) {
	screens := Screens()
	if !SupportsAV1(screens) {
		t.Fatal("全画面でのAV1初期化ができません")
	}
	var desktop Desktop
	defer desktop.Close()
	for i, screen := range screens {
		size := screen.Bounds.Size()
		if !desktop.Acquire(screen, size, 30) || len(desktop.Encode(4000000, true)) == 0 {
			t.Fatal("初回の圧縮に失敗", i)
		}
		small := image.Pt((size.X/2)&^1, (size.Y/2)&^1)
		if !desktop.Acquire(screen, small, 60) || len(desktop.Encode(4000000, true)) == 0 {
			t.Fatal("縮小後の圧縮に失敗", i)
		}
	}
}

func TestDesktopRate(t *testing.T) {
	screens := Screens()
	if len(screens) == 0 {
		t.Fatal("画面なし")
	}
	screen := screens[0]
	var desktop Desktop
	defer desktop.Close()
	var elapsed time.Duration
	for i := range 65 {
		start := time.Now()
		if !desktop.Acquire(screen, screen.Bounds.Size(), 60) {
			t.Fatal("取得失敗", i)
		}
		rate := 4000000
		if i >= 32 {
			rate = 3000000
		}
		if len(desktop.Encode(rate, i == 0 || i == 40)) == 0 {
			t.Fatal("圧縮失敗", i)
		}
		if i >= 5 {
			elapsed += time.Since(start)
		}
	}
	t.Log("取得から圧縮までの平均", elapsed/60)
}
