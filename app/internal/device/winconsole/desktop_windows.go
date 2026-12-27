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

	return onConsoleDesktop("Default")
}

// OnPhysicalWinlogonDesktop はローカルシステムが前面の Winlogon と同じデスクトップで
// 動作していることだけを確認する。サインインや UAC の状態は別に照合する。
// 呼び出し側は検査と保護画面の処理を同じ OS スレッドで行う。
func OnPhysicalWinlogonDesktop() bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	return err == nil && user != nil && user.User.Sid != nil && user.User.Sid.IsWellKnown(windows.WinLocalSystemSid) &&
		onConsoleDesktop("Winlogon")
}

func onConsoleDesktop(name string) bool {
	active := windows.WTSGetActiveConsoleSessionId()
	station, _, _ := windowStation.Call()
	current, _, _ := threadDesktop.Call(uintptr(windows.GetCurrentThreadId()))

	const desktopReadObjects = 1
	handle, _, _ := openInputDesktop.Call(0, 0, desktopReadObjects)
	if handle == 0 {
		return false
	}
	defer func() { _, _, _ = closeDesktop.Call(handle) }()

	scope := desktopScope{station: objectName(station), thread: objectName(current), input: objectName(handle)}
	if !scope.onDesktop(name) {
		return false
	}

	// 切断されたセッションでも OpenInputDesktop は復帰先を返すことがある。
	var session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil {
		return false
	}

	return sameConsole(session, active) && active == windows.WTSGetActiveConsoleSessionId()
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
