//go:build linux && !android && cgo

package input

import "testing"

func TestShortcut(t *testing.T) {
	if symbol("ControlLeft") != 0xffe3 {
		t.Fatal("左Controlのキーシンボルが不正です")
	}
}

func TestStopKey(t *testing.T) {
	if symbol("F12") != 0 {
		t.Fatal("停止キーを遠隔から送信できる")
	}
}
