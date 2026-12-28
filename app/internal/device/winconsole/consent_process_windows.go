//go:build windows && amd64

package winconsole

import (
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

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
