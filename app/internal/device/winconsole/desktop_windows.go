//go:build windows && amd64

package winconsole

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	openInputDesktop = user32.NewProc("OpenInputDesktop")
	closeDesktop     = user32.NewProc("CloseDesktop")
	desktopInfo      = user32.NewProc("GetUserObjectInformationW")
)

// OnDefaultDesktop はこのプロセスが現地の通常デスクトップで動作しているか確認する。
func OnDefaultDesktop() bool {
	const desktopReadObjects = 1
	handle, _, _ := openInputDesktop.Call(0, 0, desktopReadObjects)
	if handle == 0 {
		return false
	}
	defer func() { _, _, _ = closeDesktop.Call(handle) }()

	var name [128]uint16
	var size uint32
	const objectName = 2

	ok, _, _ := desktopInfo.Call(handle, objectName, uintptr(unsafe.Pointer(&name[0])), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&size)))
	if ok == 0 || windows.UTF16ToString(name[:]) != "Default" {
		return false
	}

	// 切断されたセッションでも OpenInputDesktop は復帰先を返すことがある。
	var session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil {
		return false
	}

	return sameConsole(session, windows.WTSGetActiveConsoleSessionId())
}
