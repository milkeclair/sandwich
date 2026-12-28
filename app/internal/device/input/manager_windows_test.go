//go:build windows && amd64

package input

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestAdministrativeWindowOwnsOnlyItsDialogGroup(t *testing.T) {
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)

	owner := hiddenAdministrativeWindow(t, 0)
	dialog := hiddenAdministrativeWindow(t, owner)
	unrelated := hiddenAdministrativeWindow(t, 0)
	target := administrativeWindow{hwnd: owner, ownerRoot: owner, pid: windows.GetCurrentProcessId()}

	if !target.owns(owner) || !target.owns(dialog) {
		t.Fatal("承認済みウィンドウが所有するダイアログを拒否した")
	}

	if target.owns(unrelated) {
		t.Fatal("同じプロセスの別ウィンドウを管理操作に含めた")
	}

	if target.matches(&managerTarget{Window: uint64(dialog), PID: target.pid}) {
		t.Fatal("前面が所有ダイアログに変わったとき、以前の対象と同一視した")
	}
}

func hiddenAdministrativeWindow(t *testing.T, owner uintptr) uintptr {
	t.Helper()
	class := windows.StringToUTF16Ptr("STATIC")
	const popup = 0x80000000 // WS_POPUP
	create := user.NewProc("CreateWindowExW")

	hwnd, _, err := create.Call(0, uintptr(unsafe.Pointer(class)), 0, popup, 0, 0, 1, 1, owner, 0, 0, 0)
	if hwnd == 0 {
		t.Fatalf("非表示のテスト用ウィンドウを作れなかった: %v", err)
	}

	destroy := user.NewProc("DestroyWindow")
	t.Cleanup(func() { _, _, _ = destroy.Call(hwnd) })

	return hwnd
}
