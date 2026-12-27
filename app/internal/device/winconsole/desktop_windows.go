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

	return consoleDesktop("Default") != 0
}

// OnPhysicalSignInDesktop はログオン済みユーザーのいない物理コンソールで、
// ローカルシステムのスレッドが前面の Winlogon に所属することを確認する。
// 呼び出し側は検査と保護画面の処理を同じ OS スレッドで行う。
func OnPhysicalSignInDesktop() bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !localSystem(windows.GetCurrentProcessToken()) {
		return false
	}
	active := consoleDesktop("Winlogon")
	if active == 0 {
		return false
	}
	present, known := SessionHasUser(active)
	return known && !present && consoleDesktop("Winlogon") == active
}

func localSystem(token windows.Token) bool {
	user, err := token.GetTokenUser()
	return err == nil && user != nil && user.User.Sid != nil && user.User.Sid.IsWellKnown(windows.WinLocalSystemSid)
}

func consoleDesktop(name string) uint32 {
	active := windows.WTSGetActiveConsoleSessionId()
	station, _, _ := windowStation.Call()
	current, _, _ := threadDesktop.Call(uintptr(windows.GetCurrentThreadId()))

	const desktopReadObjects = 1
	handle, _, _ := openInputDesktop.Call(0, 0, desktopReadObjects)
	if handle == 0 {
		return 0
	}
	defer func() { _, _, _ = closeDesktop.Call(handle) }()

	scope := desktopScope{station: objectName(station), thread: objectName(current), input: objectName(handle)}
	if !scope.onDesktop(name) {
		return 0
	}

	// 切断されたセッションでも OpenInputDesktop は復帰先を返すことがある。
	var session uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil ||
		!sameConsole(session, active) || active != windows.WTSGetActiveConsoleSessionId() {
		return 0
	}
	return active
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
