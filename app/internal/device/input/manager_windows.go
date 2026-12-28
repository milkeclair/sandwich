//go:build windows && amd64

package input

import (
	"context"
	"image"
	"math"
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
func (*keyboard) administrativeTarget(event Event) *managerTarget {
	target, err := currentAdministrativeWindow()
	if err != nil {
		return nil
	}

	defer func() { _ = windows.CloseHandle(target.process) }()

	switch event.Kind {
	case moveEvent, buttonEvent:
		if event.X < math.MinInt32 || event.X > math.MaxInt32 || event.Y < math.MinInt32 || event.Y > math.MaxInt32 ||
			!target.contains(int32(event.X), int32(event.Y)) {
			return nil
		}
	case wheelEvent:
		if !target.cursorScoped() {
			return nil
		}
	case keyEvent:
	default:
		return nil
	}

	return &managerTarget{Window: uint64(target.hwnd), PID: target.pid}
}

func (target administrativeWindow) apply(action managerAction) bool {
	if !target.active() {
		return false
	}

	if !managerModifiersReleased() {
		return false
	}

	switch action.Kind {
	case keyEvent:
		return target.stroke(action.Code)
	case textAction:
		return target.typeText(action.Text)
	case moveEvent:
		return target.pointer(action.Point, "")
	case clickAction:
		return target.pointer(action.Point, action.Code)
	case wheelEvent:
		return target.cursorScoped() && mouse(mouseWheel, uint32(action.Scroll&math.MaxUint32))
	}

	return false
}

func managerModifiersReleased() bool {
	for _, code := range []uintptr{windows.VK_SHIFT, windows.VK_CONTROL, windows.VK_MENU, windows.VK_LWIN, windows.VK_RWIN} {
		flags, _, _ := keyState.Call(code)
		if flags&0x8000 != 0 {
			return false
		}
	}

	return true
}

func (target administrativeWindow) contains(x, y int32) bool {
	return winconsole.PointInWindow(winconsole.WindowTarget{Window: windows.HWND(target.hwnd), PID: target.pid}, image.Pt(int(x), int(y)))
}

func (target administrativeWindow) pointer(point *managerPoint, button string) bool {
	x, y := *point.X, *point.Y
	if !target.contains(x, y) {
		return false
	}

	if moved, _, _ := cursor.Call(uintptr(winconsole.CoordinateBits(x)), uintptr(winconsole.CoordinateBits(y))); moved == 0 {
		return false
	}

	if button == "" {
		return true
	}

	if !target.cursorScoped() {
		return false
	}

	flag := leftDown
	if button == rightButton {
		flag = rightDown
	}

	return target.pair(
		packet{fields: [4]uint32{0, 0, 0, flag}},
		packet{fields: [4]uint32{0, 0, 0, flag * upFactor}},
	)
}

func (target administrativeWindow) cursorScoped() bool {
	var point struct{ X, Y int32 }
	ok, _, _ := physicalCursor.Call(uintptr(unsafe.Pointer(&point)))

	return ok != 0 && target.contains(point.X, point.Y) && target.active()
}

func (target administrativeWindow) stroke(name string) bool {
	return sendKeyStroke(lookup(name), target.active)
}

func (target administrativeWindow) pair(down, up packet) bool {
	return sendInputBatch([]packet{down, up}, target.active)
}

func (target administrativeWindow) typeText(text string) bool {
	for _, character := range text {
		if !sendUnicodeStroke(character, target.active) {
			return false
		}
	}

	return true
}
