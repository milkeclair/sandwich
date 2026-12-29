//go:build darwin && !ios && cgo

package main

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework Carbon -framework WebKit
void observeViewer(void *handle, int active);
void lockViewer(void *handle, int enabled);
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

func monitorViewer(win application.Window, mode string) {
	application.InvokeAsync(func() {
		var active C.int
		if mode == trayViewing {
			active = 1
		}

		C.observeViewer(win.NativeWindow(), active)
	})
}

func (desktop *runtimeState) pointerRequest(win application.Window, msg string) bool {
	if msg != "sandwich:lock" && msg != "sandwich:unlock" {
		return false
	}

	if win == nil || win != desktop.window {
		return true
	}

	application.InvokeAsync(func() {
		_, mode := desktop.tray.current()
		var enabled C.int
		if msg == "sandwich:lock" && mode == trayViewing && win.IsFocused() {
			enabled = 1
		}

		C.lockViewer(win.NativeWindow(), enabled)
	})
	return true
}
