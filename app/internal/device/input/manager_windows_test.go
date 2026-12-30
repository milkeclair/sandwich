//go:build windows && amd64

package input

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestDialogScope(t *testing.T) {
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

func TestManagerRebind(t *testing.T) {
	start := administrativeWindow{hwnd: 42, pid: 7}
	next := administrativeWindow{hwnd: 43, pid: 8}
	window := managedWindow{target: start}
	open := func() (administrativeWindow, error) { return next, nil }

	if window.bind(&managerTarget{Window: uint64(start.hwnd), PID: start.pid}, open) || window.target != start {
		t.Fatal("以前の操作を新しい前面に渡した")
	}

	if !window.bind(&managerTarget{Window: uint64(next.hwnd), PID: next.pid}, open) || window.target != next {
		t.Fatal("照合済みの新しい前面を採用できなかった")
	}
}

func TestAbsoluteClickPoint(t *testing.T) {
	position := physicalPoint{X: -30, Y: 20}
	event := Event{X: -30, Y: 20, Monitor: 4}

	if !position.matches(event, 4) || position.matches(event, 3) {
		t.Fatal("クリック前のモニターを照合できなかった")
	}

	event.X++

	if position.matches(event, 4) {
		t.Fatal("移動していない座標でクリックを受け付けた")
	}
}
