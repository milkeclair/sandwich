//go:build windows && amd64

package winconsole

import "golang.org/x/sys/windows"

var physicalKeyState = user32.NewProc("GetAsyncKeyState")

// PhysicalStopRequested checks F12 on the worker's current desktop.
func PhysicalStopRequested() bool {
	flags, _, _ := physicalKeyState.Call(windows.VK_F12)

	const currentlyDown = 0x8000

	return flags&currentlyDown != 0
}
