//go:build windows && amd64

package winconsole

import (
	"os"

	"golang.org/x/sys/windows"
)

func DialConsolePipe(path string, peer *ConsolePeer) (*ConsolePipe, error) {
	if peer == nil || !IsConsolePipe(path) || !OnDefaultDesktop() {
		return nil, os.ErrPermission
	}

	handle, err := dialLocalPipe(path, pipeClientAccess)
	if err != nil {
		return nil, err
	}

	return bindConsolePipe(handle, peer.CheckServer)
}

func dialLocalPipe(path string, access uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	const flags = windows.FILE_FLAG_OVERLAPPED | windows.SECURITY_SQOS_PRESENT | windows.SECURITY_IDENTIFICATION

	return windows.CreateFile(name, access, 0, nil, windows.OPEN_EXISTING, flags, 0)
}
