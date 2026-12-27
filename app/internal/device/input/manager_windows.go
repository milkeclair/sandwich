//go:build windows && amd64

package input

import (
	"context"
	"math"
	"os"
	"unicode/utf16"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

var (
	windowProcess       = user.NewProc("GetWindowThreadProcessId")
	physicalPointWindow = user.NewProc("WindowFromPhysicalPoint")
	ancestorWindow      = user.NewProc("GetAncestor")
	physicalCursor      = user.NewProc("GetPhysicalCursorPos")
)

type administrativeWindow struct {
	hwnd      uintptr
	ownerRoot uintptr
	pid       uint32
	process   windows.Handle
}

// ServeAdministrativeWindow は共有開始後の最初の操作で、前面の管理者ウィンドウを固定する。
// approved は通信路の照合とは別に、監督側で確認した操作の許可を返す。
func ServeAdministrativeWindow(ctx context.Context, pipe *winconsole.ConsolePipe, approved func() bool) error {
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
	if action.Kind == "keepalive" {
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
	defer token.Close()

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
	defer windows.CloseHandle(target.process)

	switch event.Kind {
	case "move", buttonEvent:
		if event.X < math.MinInt32 || event.X > math.MaxInt32 || event.Y < math.MinInt32 || event.Y > math.MaxInt32 ||
			!target.contains(int32(event.X), int32(event.Y)) {
			return nil
		}
	case "wheel":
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
	case "key":
		return target.stroke(action.Code)
	case "text":
		return target.typeText(action.Text)
	case "move", "click":
		return target.pointer(action)
	case "wheel":
		return target.cursorScoped() && mouse(mouseWheel, uint32(action.Scroll&math.MaxUint32))
	}

	return false
}

func managerModifiersReleased() bool {
	for _, code := range []uintptr{windows.VK_SHIFT, windows.VK_CONTROL, windows.VK_MENU, windows.VK_LWIN, windows.VK_RWIN} {
		state, _, _ := keyState.Call(code)
		if state&0x8000 != 0 {
			return false
		}
	}

	return true
}

func (target administrativeWindow) contains(x, y int32) bool {
	point := uintptr(uint64(uint32(x)) | uint64(uint32(y))<<32)
	hwnd, _, _ := physicalPointWindow.Call(point)
	if hwnd == 0 || processForWindow(hwnd) != target.pid {
		return false
	}
	const rootAncestor = 2
	root, _, _ := ancestorWindow.Call(hwnd, rootAncestor)

	return root == target.hwnd
}

func (target administrativeWindow) pointer(action managerAction) bool {
	x, y := *action.Point.X, *action.Point.Y
	if !target.contains(x, y) {
		return false
	}

	if moved, _, _ := cursor.Call(uintptr(x), uintptr(y)); moved == 0 {
		return false
	}
	if action.Kind == "move" {
		return true
	}

	if !target.cursorScoped() {
		return false
	}

	flag := leftDown
	if action.Code == "right" {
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
	code := lookup(name)
	if code == 0 {
		return false
	}

	var flags uint32
	if code >= 0x21 && code <= 0x2e {
		flags = 1
	}

	return target.pair(
		packet{kind: 1, fields: [4]uint32{uint32(code), flags}},
		packet{kind: 1, fields: [4]uint32{uint32(code), flags | 2}},
	)
}

func (target administrativeWindow) pair(down, up packet) bool {
	return target.batch([]packet{down, up})
}

func (target administrativeWindow) typeText(text string) bool {
	for _, character := range text {
		var units [2]uint16
		var packets [4]packet
		input := packets[:0]
		for _, code := range utf16.AppendRune(units[:0], character) {
			pair := unicodePair(code)
			input = append(input, pair[:]...)
		}
		if !target.batch(input) {
			return false
		}
	}

	return true
}

func (target administrativeWindow) batch(input []packet) bool {
	if !target.active() {
		return false
	}

	// 押下と解放を同じ呼び出しで送り、接続越しに押下状態を保持しない。
	count, _, _ := send.Call(uintptr(len(input)), uintptr(unsafe.Pointer(&input[0])), unsafe.Sizeof(input[0]))
	if count%2 != 0 && count < uintptr(len(input)) && target.active() {
		_ = inject(&input[count])
	}

	return count == uintptr(len(input))
}
