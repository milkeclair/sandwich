//go:build !android

package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type screenWindow struct {
	application.Window
	full bool
}

func (w *screenWindow) ToggleFullscreen() { w.full = !w.full }

func (w *screenWindow) IsFullscreen() bool { return w.full }

func (w *screenWindow) UnFullscreen() { w.full = false }

func TestFullWindow(t *testing.T) {
	win := &screenWindow{}
	desktop := runtimeState{}
	desktop.window = win
	desktop.windowMessage(win, "sandwich:fullscreen")

	if !win.full {
		t.Fatal("全画面になりません")
	}
}

func TestWindowed(t *testing.T) {
	win := &screenWindow{full: true}
	desktop := runtimeState{}
	desktop.window = win
	desktop.windowMessage(win, "sandwich:windowed")

	if win.full {
		t.Fatal("通常表示に戻りません")
	}
}

func TestForeignFullscreen(t *testing.T) {
	win := &screenWindow{}
	desktop := runtimeState{}
	desktop.window = &screenWindow{}
	desktop.windowMessage(win, "sandwich:fullscreen")

	if win.full {
		t.Fatal("別ウィンドウの操作を受け付けました")
	}
}
