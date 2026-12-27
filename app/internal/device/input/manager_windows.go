//go:build windows && amd64

package input

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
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

type taskManagerWindow struct {
	hwnd    uintptr
	pid     uint32
	process windows.Handle
}

// ServeTaskManager は承認済みのローカル経路を、現在のタスクマネージャーに限定する。
// approved は通信路の照合とは別に、監督側で確認した操作の許可を返す。
func ServeTaskManager(ctx context.Context, pipe *winconsole.ConsolePipe, approved func() bool) error {
	if pipe == nil {
		return os.ErrInvalid
	}
	if approved == nil || !approved() || !windows.GetCurrentProcessToken().IsElevated() || !CanApprove() {
		_ = pipe.Close()

		return os.ErrPermission
	}

	target, err := currentTaskManager()
	if err != nil {
		_ = pipe.Close()

		return err
	}
	defer windows.CloseHandle(target.process)

	return serveManager(ctx, pipe, managerSession{
		approved: func() bool { return approved() && target.active() },
		apply:    target.apply,
	})
}

func currentTaskManager() (taskManagerWindow, error) {
	hwnd, _, _ := foregroundWindow.Call()
	pid := processForWindow(hwnd)
	if pid == 0 {
		return taskManagerWindow{}, os.ErrPermission
	}

	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return taskManagerWindow{}, err
	}

	target := taskManagerWindow{hwnd: hwnd, pid: pid, process: process}
	if !taskManagerImage(process) || !target.active() {
		_ = windows.CloseHandle(process)

		return taskManagerWindow{}, os.ErrPermission
	}

	return target, nil
}

func taskManagerImage(process windows.Handle) bool {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return false
	}

	var image [windows.MAX_PATH]uint16
	size := uint32(len(image))
	if windows.QueryFullProcessImageName(process, 0, &image[0], &size) != nil {
		return false
	}

	return strings.EqualFold(windows.UTF16ToString(image[:]), filepath.Join(system, "Taskmgr.exe"))
}

func processForWindow(hwnd uintptr) uint32 {
	var pid uint32
	ok, _, _ := windowProcess.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if ok == 0 {
		return 0
	}

	return pid
}

func (target taskManagerWindow) active() bool {
	if stop, _, _ := keyState.Call(windows.VK_F12); stop&0x8000 != 0 || !CanApprove() {
		return false
	}

	hwnd, _, _ := foregroundWindow.Call()
	status, err := windows.WaitForSingleObject(target.process, 0)
	return hwnd == target.hwnd && processForWindow(hwnd) == target.pid && err == nil && status == uint32(windows.WAIT_TIMEOUT)
}

func (target taskManagerWindow) apply(action managerAction) bool {
	if !target.active() {
		return false
	}
	if action.Kind == "keepalive" {
		return true
	}
	if !managerModifiersReleased() {
		return false
	}

	switch action.Kind {
	case "key":
		return target.stroke(action.Code)
	case "move", "click", "wheel":
		return target.pointer(action)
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

func (target taskManagerWindow) contains(x, y int32) bool {
	point := uintptr(uint64(uint32(x)) | uint64(uint32(y))<<32)
	hwnd, _, _ := physicalPointWindow.Call(point)
	if hwnd == 0 || processForWindow(hwnd) != target.pid {
		return false
	}
	const rootAncestor = 2
	root, _, _ := ancestorWindow.Call(hwnd, rootAncestor)

	return root == target.hwnd
}

func (target taskManagerWindow) pointer(action managerAction) bool {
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

	var point struct{ X, Y int32 }
	ok, _, _ := physicalCursor.Call(uintptr(unsafe.Pointer(&point)))
	if ok == 0 || !target.contains(point.X, point.Y) || !target.active() {
		return false
	}

	if action.Kind == "wheel" {
		return mouse(mouseWheel, uint32(action.Scroll&math.MaxUint32))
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

func (target taskManagerWindow) stroke(name string) bool {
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

func (target taskManagerWindow) pair(down, up packet) bool {
	if !target.active() {
		return false
	}

	// 押下と解放を同じ呼び出しで送り、接続越しに押下状態を保持しない。
	input := [2]packet{down, up}
	count, _, _ := send.Call(2, uintptr(unsafe.Pointer(&input[0])), unsafe.Sizeof(down))
	if count == 1 && target.active() {
		_ = inject(&up)
	}

	return count == 2
}
