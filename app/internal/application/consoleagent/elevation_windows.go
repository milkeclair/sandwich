//go:build windows && amd64

package consoleagent

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

var (
	shellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	ole32          = windows.NewLazySystemDLL("ole32.dll")
	beginApartment = ole32.NewProc("CoInitializeEx")
	endApartment   = ole32.NewProc("CoUninitialize")
)

type shellExecuteInfo struct {
	shellHeader
	shellCommand
	shellResult
	process windows.Handle
}

type shellHeader struct {
	size  uint32
	mask  uint32
	owner windows.HWND
}

type shellCommand struct {
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
}

type shellClass struct {
	item     uintptr
	class    *uint16
	classKey windows.Handle
}

type shellResult struct {
	instance windows.Handle
	shellClass
	hotkey uint32
	icon   windows.Handle
}

// Windows x64 の SHELLEXECUTEINFOW のサイズと hProcess の位置を維持する。
var (
	_ [unsafe.Sizeof(shellExecuteInfo{})]byte           = [112]byte{}
	_ [unsafe.Offsetof(shellExecuteInfo{}.process)]byte = [104]byte{}
)

func elevate(path string, offer winconsole.PipeLaunch) (windows.Handle, error) {
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return 0, err
	}

	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	arguments, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(offer.Args()))
	if err != nil {
		return 0, err
	}

	directory, err := windows.UTF16PtrFromString(filepath.Dir(path))
	if err != nil {
		return 0, err
	}

	const retainProcess = 0x40
	const waitForLaunch = 0x100
	info := shellExecuteInfo{
		mask: retainProcess | waitForLaunch, verb: verb, file: file,
		parameters: arguments, directory: directory, show: windows.SW_SHOWNORMAL,
	}
	info.size = uint32(unsafe.Sizeof(info))

	return runElevation(&info)
}

func runElevation(info *shellExecuteInfo) (windows.Handle, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const singleThreaded = 2
	const disableOLE1DDE = 4

	result, _, _ := beginApartment.Call(0, singleThreaded|disableOLE1DDE)
	if status := winconsole.HRESULT(result); status.Failed() {
		return 0, syscall.Errno(status)
	}

	defer func() { _, _, _ = endApartment.Call() }()

	ok, _, err := shellExecuteEx.Call(uintptr(unsafe.Pointer(info)))
	if ok == 0 {
		return 0, err
	}

	if info.process == 0 {
		return 0, os.ErrPermission
	}

	return info.process, nil
}
