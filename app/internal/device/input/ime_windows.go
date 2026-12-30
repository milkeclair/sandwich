//go:build windows && amd64

package input

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	defaultIME = windows.NewLazySystemDLL("imm32.dll").NewProc("ImmGetDefaultIMEWnd")
	sendTimed  = user.NewProc("SendMessageTimeoutW")
)

type imeTarget struct {
	active, focus windows.HWND
	window        uintptr
}

func imeRequest(code string) (uintptr, bool) {
	switch code {
	case "IMEOn":
		return 1, true
	case "IMEOff":
		return 0, true
	default:
		return 0, false
	}
}

func focusedIME(monitor uint32) imeTarget {
	var info windows.GUIThreadInfo

	info.Size = uint32(unsafe.Sizeof(info))
	if monitor == 0 || windows.GetGUIThreadInfo(0, &info) != nil || info.Active == 0 || info.Focus == 0 {
		return imeTarget{}
	}

	current, _, _ := monitorFromWindow.Call(uintptr(info.Active), 0)
	if current == 0 || monitorID(current) != monitor {
		return imeTarget{}
	}

	window, _, _ := defaultIME.Call(uintptr(info.Focus))

	return imeTarget{active: info.Active, focus: info.Focus, window: window}
}

func (target imeTarget) matches(current imeTarget) bool {
	return target.window != 0 && target.focus != 0 && target.active != 0 && target == current
}

// 仮想キーの送出に成功してもIMEが開閉しないため、入力欄が使うIMEに状態を指定する。
func setIME(monitor uint32, open uintptr) bool {
	target := focusedIME(monitor)
	if !target.matches(focusedIME(monitor)) {
		return false
	}

	const (
		imeControl  = 0x0283
		setOpen     = 0x0006
		abortHung   = 0x0002
		errorOnExit = 0x0020
		timeoutMS   = 100
	)
	var result uintptr
	sent, _, _ := sendTimed.Call(target.window, imeControl, setOpen, open, abortHung|errorOnExit, timeoutMS, uintptr(unsafe.Pointer(&result)))

	return sent != 0 && result == 0
}
