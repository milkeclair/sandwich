//go:build windows && amd64

package input

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	enumWindows     = user.NewProc("EnumWindows")
	visible         = user.NewProc("IsWindowVisible")
	minimized       = user.NewProc("IsIconic")
	enabled         = user.NewProc("IsWindowEnabled")
	windowStyle     = user.NewProc("GetWindowLongPtrW")
	activateWindow  = user.NewProc("SetForegroundWindow")
	windowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
	focusWindow     = windows.NewCallback(selectWindow)
)

func selectWindow(window, target uintptr) uintptr {
	monitor, _, _ := monitorFromWindow.Call(window, 0)
	if uint32(monitor) != uint32(target) {
		return 1
	}
	shown, _, _ := visible.Call(window)
	iconic, _, _ := minimized.Call(window)
	accepts, _, _ := enabled.Call(window)
	if shown == 0 || iconic != 0 || accepts == 0 {
		return 1
	}
	const (
		extendedStyle = ^uintptr(19) // GWL_EXSTYLE (-20)
		toolWindow    = 0x80
		noActivate    = 0x08000000
		cloaked       = 14
	)
	style, _, _ := windowStyle.Call(window, extendedStyle)
	if style&(toolWindow|noActivate) != 0 {
		return 1
	}
	// 別の仮想デスクトップのウィンドウも IsWindowVisible では表示中になる。
	var hidden uint32
	result, _, _ := windowAttribute.Call(window, cloaked, uintptr(unsafe.Pointer(&hidden)), unsafe.Sizeof(hidden))
	if result != 0 || hidden != 0 {
		return 1
	}
	_, _, _ = activateWindow.Call(window)
	return 0
}
