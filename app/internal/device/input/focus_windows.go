//go:build windows && amd64

package input

import (
	"math"
	"time"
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
	if uintptr(monitorID(monitor)) != target {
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

	accepted, _, _ := activateWindow.Call(window)
	if accepted != 0 {
		waitFocus(func() bool {
			current, _, _ := foregroundWindow.Call()

			return current == window
		})
	}

	return 0
}

// 端末間で共有するモニターIDは、列挙時と同じ下位32ビットを使う。
func monitorID(handle uintptr) uint32 { return uint32(handle & math.MaxUint32) }

// 別プロセスのウィンドウは、前面化の要求が成功しても切り替えが後から反映される。
// ここで待つ間は入力の順序を保ち、待機後もキーを送る直前のモニター照合を行う。
func waitFocus(ready func() bool) {
	const (
		limit    = 40 * time.Millisecond
		interval = 2 * time.Millisecond
	)

	deadline := time.Now().Add(limit)
	for !ready() && time.Now().Before(deadline) {
		time.Sleep(interval)
	}
}
