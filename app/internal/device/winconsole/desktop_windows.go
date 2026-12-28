//go:build windows && amd64

package winconsole

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	openInputDesktop = user32.NewProc("OpenInputDesktop")
	closeDesktop     = user32.NewProc("CloseDesktop")
	desktopInfo      = user32.NewProc("GetUserObjectInformationW")
	windowStation    = user32.NewProc("GetProcessWindowStation")
	threadDesktop    = user32.NewProc("GetThreadDesktop")
)

// OnDefaultDesktop はこのプロセスが現地の通常デスクトップで動作しているか確認する。
func OnDefaultDesktop() bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	station, _, _ := windowStation.Call()
	current, _, _ := threadDesktop.Call(uintptr(windows.GetCurrentThreadId()))

	const desktopReadObjects = 1
	handle, _, _ := openInputDesktop.Call(0, 0, desktopReadObjects)
	if handle == 0 {
		return false
	}
	defer func() { _, _, _ = closeDesktop.Call(handle) }()

	scope := desktopScope{station: objectName(station), thread: objectName(current), input: objectName(handle)}
	if !scope.interactive() {
		return false
	}

	// 切断されたセッションでも OpenInputDesktop は復帰先を返すことがある。
	var session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil {
		return false
	}

	return sameConsole(session, windows.WTSGetActiveConsoleSessionId())
}

func objectName(handle uintptr) string {
	if handle == 0 {
		return ""
	}

	var name [128]uint16
	var size uint32
	const nameInformation = 2

	ok, _, _ := desktopInfo.Call(handle, nameInformation, uintptr(unsafe.Pointer(&name[0])), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return ""
	}

	return windows.UTF16ToString(name[:])
}
