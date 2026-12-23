//go:build linux && !android && cgo

package virtual

import "testing"

func TestUnavailable(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", t.TempDir()+"/missing")

	if client := Open("Virtual-1"); client != nil {
		client.Close()
		t.Fatal("存在しない画面で入力開始")
	}
}

func TestOutside(t *testing.T) {
	var client Client
	if client.Move(1280, 0, 1280, 800) {
		t.Fatal("共有画面の範囲外")
	}
}
