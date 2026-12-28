//go:build windows && amd64

package input

import (
	"context"
	"os"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

var (
	windowProcess  = user.NewProc("GetWindowThreadProcessId")
	ancestorWindow = user.NewProc("GetAncestor")
	physicalCursor = user.NewProc("GetPhysicalCursorPos")
)

type administrativeWindow struct {
	hwnd      uintptr
	ownerRoot uintptr
	pid       uint32
	process   windows.Handle
}

type AdministrativeWindow struct {
	Approved func() bool
	Share    string
	Started  func(string)
}

// Serve は共有開始後の最初の操作で、前面の管理者ウィンドウを固定する。
// approved は通信路の照合とは別に、監督側で確認した操作の許可を返す。
func (session AdministrativeWindow) Serve(ctx context.Context, pipe *winconsole.ConsolePipe) error {
	approved, share, started := session.Approved, session.Share, session.Started

	if pipe == nil {
		return os.ErrInvalid
	}

	if approved == nil || !approved() || !windows.GetCurrentProcessToken().IsElevated() || !CanApprove() {
		_ = pipe.Close()

		return os.ErrPermission
	}

	window := &managedWindow{}
	defer window.close()

	return serveManager(ctx, pipe, managerSession{
		approved: func() bool { return approved() && window.active() },
		apply:    window.apply,
		started:  started,
		share:    share,
	})
}

type managedWindow struct {
	target administrativeWindow
}

func (window *managedWindow) close() {
	if window.target.process != 0 {
		_ = windows.CloseHandle(window.target.process)
	}
}

func (window *managedWindow) active() bool {
	if window.target.process == 0 {
		return managerDesktopSafe()
	}

	return window.target.activeWindow() != 0
}

func (window *managedWindow) apply(action managerAction) bool {
	if action.Kind == keepaliveAction {
		return window.active()
	}

	if window.target.process == 0 {
		target, err := currentAdministrativeWindow()
		if err != nil {
			return false
		}

		if !target.matches(action.Target) {
			_ = windows.CloseHandle(target.process)

			return false
		}

		window.target = target
	}

	// 同じ親に属するダイアログでも、送出時とは別の前面に入力を移さない。
	target := window.target
	target.hwnd = target.activeWindow()

	return target.hwnd != 0 && target.matches(action.Target) && target.apply(action)
}

func (target administrativeWindow) matches(expected *managerTarget) bool {
	return expected != nil && expected.Window == uint64(target.hwnd) && expected.PID == target.pid
}

func currentAdministrativeWindow() (administrativeWindow, error) {
	hwnd, _, _ := foregroundWindow.Call()

	pid := processForWindow(hwnd)
	if pid == 0 {
		return administrativeWindow{}, os.ErrPermission
	}

	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return administrativeWindow{}, err
	}

	root := windowOwnerRoot(hwnd)

	target := administrativeWindow{hwnd: hwnd, ownerRoot: root, pid: pid, process: process}
	if !elevatedProcess(process) || !target.active() {
		_ = windows.CloseHandle(process)

		return administrativeWindow{}, os.ErrPermission
	}

	return target, nil
}

func elevatedProcess(process windows.Handle) bool {
	var token windows.Token
	if windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token) != nil {
		return false
	}

	defer func() { _ = token.Close() }()

	return token.IsElevated()
}

func processForWindow(hwnd uintptr) uint32 {
	var pid uint32

	ok, _, _ := windowProcess.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if ok == 0 {
		return 0
	}

	return pid
}

func (target administrativeWindow) active() bool {
	return target.hwnd != 0 && target.activeWindow() == target.hwnd
}

func (target administrativeWindow) activeWindow() uintptr {
	if !managerDesktopSafe() {
		return 0
	}

	hwnd, _, _ := foregroundWindow.Call()

	status, err := windows.WaitForSingleObject(target.process, 0)
	if err != nil || status != uint32(windows.WAIT_TIMEOUT) || !target.owns(hwnd) {
		return 0
	}

	return hwnd
}

func (target administrativeWindow) owns(hwnd uintptr) bool {
	return hwnd != 0 && target.ownerRoot != 0 && processForWindow(hwnd) == target.pid &&
		windowOwnerRoot(hwnd) == target.ownerRoot && processForWindow(target.ownerRoot) == target.pid
}

func windowOwnerRoot(hwnd uintptr) uintptr {
	const rootOwner = 3 // GA_ROOTOWNER
	root, _, _ := ancestorWindow.Call(hwnd, rootOwner)

	return root
}

func managerDesktopSafe() bool {
	stop, _, _ := keyState.Call(windows.VK_F12)

	return stop&0x8000 == 0 && CanApprove()
}

// administrativeTarget は通常入力の時点で昇格済みウィンドウが対象か判断する。
// 実行側では別途、前面ウィンドウを固定して毎回照合する。
