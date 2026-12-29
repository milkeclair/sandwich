//go:build linux && !android && cgo

package input

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/input/virtual"
)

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

func TestUnselectedMonitor(t *testing.T) {
	driver := wayland{pointer: 1, focus: 1}
	if !driver.apply(Event{Kind: moveEvent, Relative: true, Monitor: 2, X: 12}) || driver.pointer != 1 {
		t.Fatal("未選択の画面への移動を受理した")
	}
}

func TestRelativeReset(t *testing.T) {
	driver := wayland{native: map[uint32]*virtual.Client{1: {}}}
	driver.release()

	if !driver.relativeTarget(1) {
		t.Fatal("固定直後の共有出力を認識できない")
	}
}
