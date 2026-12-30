//go:build linux && !android && cgo

package main

import (
	"image"
	"os"
	"testing"
)

func TestHyprlandCenter(t *testing.T) {
	window := focusedWindow{PID: os.Getpid(), At: [2]int{-1000, 300}, Size: [2]int{800, 600}}

	target, ok := (cursorPoint{X: 0.5, Y: 0.5}).position(window, image.Pt(-500, 310))
	if !ok || target != image.Pt(-600, 600) {
		t.Fatal(target)
	}
}

func TestHyprlandOutside(t *testing.T) {
	window := focusedWindow{PID: os.Getpid(), Size: [2]int{800, 600}}
	if _, ok := (cursorPoint{X: 0.5, Y: 0.5}).position(window, image.Pt(800, 300)); ok {
		t.Fatal("ウィンドウ外のカーソルを移動した")
	}
}

func TestHyprlandOtherProcess(t *testing.T) {
	window := focusedWindow{PID: -1, Size: [2]int{800, 600}}
	if _, ok := (cursorPoint{X: 0.5, Y: 0.5}).position(window, image.Pt(50, 80)); ok {
		t.Fatal("別のプロセスに移動した")
	}
}
