//go:build linux && !android && cgo

package virtual

import (
	"math"
	"testing"
)

func TestUnavailable(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", t.TempDir()+"/missing")

	if client := Open("Virtual-1"); client != nil {
		client.Close()
		t.Fatal("存在しない画面で入力開始")
	}
}

func TestOutside(t *testing.T) {
	if _, ok := coordinate(1280, 1280); ok {
		t.Fatal("共有画面の範囲外")
	}
}

func TestLastPixel(t *testing.T) {
	got, ok := coordinate(1279, 1280)
	if !ok || got.position != 1279 || got.extent != 1280 {
		t.Fatal(got)
	}
}

func TestOversizedAxis(t *testing.T) {
	extent := int64(math.MaxInt32) + 1
	if _, ok := coordinate(0, int(extent)); ok {
		t.Fatal("Waylandで表せない画面寸法を受理した")
	}
}
