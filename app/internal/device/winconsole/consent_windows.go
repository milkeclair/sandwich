//go:build windows && amd64

package winconsole

import (
	"image"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	isProtectedFile    = windows.NewLazySystemDLL("sfc.dll").NewProc("SfcIsFileProtected")
	getWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
)

// CurrentPhysicalLogon reads the current console identity without keeping a user name.
func CurrentPhysicalLogon() (PhysicalLogon, bool) {
	session := windows.WTSGetActiveConsoleSessionId()
	if !attachedConsole(session) {
		return PhysicalLogon{}, false
	}

	const sessionInfoEx = 25 // WTSSessionInfoEx
	var buffer *byte
	var size uint32

	ok, _, _ := querySessionUser.Call(0, uintptr(session), sessionInfoEx, uintptr(unsafe.Pointer(&buffer)), uintptr(unsafe.Pointer(&size)))
	if buffer != nil {
		defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(buffer)))
	}

	if ok == 0 || buffer == nil || !IsConsoleSignedIn(session) {
		return PhysicalLogon{}, false
	}

	return unlockedLogon(unsafe.Slice(buffer, size), windows.WTSGetActiveConsoleSessionId())
}

// ConsentDesktop pins the observed consent window and its process within the approved logon.
// The caller must keep inspection and any capture on the same OS thread.
type ConsentDesktop struct {
	logon   PhysicalLogon
	window  windows.HWND
	pid     uint32
	mu      sync.Mutex
	process windows.Handle
}

// OpenConsentDesktop only recognises the foreground Windows consent process on Winlogon.
// It does not grant access to the desktop or supply consent to Windows.
func OpenConsentDesktop(expected PhysicalLogon) (*ConsentDesktop, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !localSystem(windows.GetCurrentProcessToken()) || !consentLogon(expected) {
		return nil, os.ErrPermission
	}

	window := windows.GetForegroundWindow()

	pid := windowPID(window)
	if pid == 0 {
		return nil, os.ErrPermission
	}

	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return nil, err
	}

	scope := &ConsentDesktop{logon: expected, window: window, pid: pid, process: process}
	if !scope.protectedProcess() || !scope.Active() {
		_ = scope.Close()

		return nil, os.ErrPermission
	}

	return scope, nil
}

func (scope *ConsentDesktop) Active() bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	scope.mu.Lock()
	defer scope.mu.Unlock()

	if scope.process == 0 || !localSystem(windows.GetCurrentProcessToken()) || !consentLogon(scope.logon) || !processAlive(scope.process) {
		return false
	}

	window := windows.GetForegroundWindow()

	return window == scope.window && windowPID(window) == scope.pid
}

// HitTest confirms the physical point belongs to the pinned confirmation window.
func (scope *ConsentDesktop) HitTest(point image.Point) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	return scope.Active() && PointInWindow(WindowTarget{Window: scope.window, PID: scope.pid}, point) && scope.Active()
}

// Bounds returns the visible bounds of the pinned confirmation window in physical pixels.
func (scope *ConsentDesktop) Bounds() (image.Rectangle, bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !scope.Active() || getWindowAttribute.Find() != nil {
		return image.Rectangle{}, false
	}

	const extendedFrameBounds = 9 // DWMWA_EXTENDED_FRAME_BOUNDS
	var rect struct{ left, top, right, bottom int32 }

	result, _, _ := getWindowAttribute.Call(uintptr(scope.window), extendedFrameBounds, uintptr(unsafe.Pointer(&rect)), unsafe.Sizeof(rect))
	if HRESULT(result).Failed() || !scope.Active() {
		return image.Rectangle{}, false
	}

	bounds := image.Rectangle{Min: image.Pt(int(rect.left), int(rect.top)), Max: image.Pt(int(rect.right), int(rect.bottom))}

	return bounds, !bounds.Empty()
}

func (scope *ConsentDesktop) Close() error {
	scope.mu.Lock()
	defer scope.mu.Unlock()

	if scope.process == 0 {
		return nil
	}

	handle := scope.process
	scope.process = 0

	return windows.CloseHandle(handle)
}

func consentLogon(expected PhysicalLogon) bool {
	if expected.Session == 0 || consoleDesktop("Winlogon") != expected.Session {
		return false
	}

	current, ok := CurrentPhysicalLogon()

	return expected.Matches(current, ok) && consoleDesktop("Winlogon") == expected.Session
}

func windowPID(window windows.HWND) uint32 {
	var pid uint32

	if window == 0 {
		return 0
	}

	if _, err := windows.GetWindowThreadProcessId(window, &pid); err != nil {
		return 0
	}

	return pid
}

func (scope *ConsentDesktop) protectedProcess() bool {
	process, pid, expectedSession := scope.process, scope.pid, scope.logon.Session
	var session uint32
	if windows.ProcessIdToSessionId(pid, &session) != nil || session != expectedSession {
		return false
	}

	if _, err := systemProcessSID(process); err != nil {
		return false
	}

	folder, err := windows.KnownFolderPath(windows.FOLDERID_System, 0)
	if err != nil {
		return false
	}

	expected := filepath.Join(folder, "consent.exe")
	var name [windows.MAX_PATH]uint16

	length := uint32(len(name))
	if windows.QueryFullProcessImageName(process, 0, &name[0], &length) != nil ||
		!sameLocalImage(expected, windows.UTF16ToString(name[:])) {
		return false
	}

	path, err := windows.UTF16PtrFromString(expected)
	if err != nil || isProtectedFile.Find() != nil {
		return false
	}

	protected, _, _ := isProtectedFile.Call(0, uintptr(unsafe.Pointer(path)))

	return protected != 0
}
