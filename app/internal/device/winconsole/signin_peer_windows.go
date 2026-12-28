//go:build windows && amd64

package winconsole

import (
	"os"

	"golang.org/x/sys/windows"
)

func pinLoginPeer(process windows.Handle, name string) (*ConsolePeer, error) {
	image, err := openConsoleImage(name)
	if err != nil {
		return nil, err
	}

	defer func() { _ = image.Close() }()

	if !image.MatchesProcess(process) {
		return nil, os.ErrPermission
	}

	return pinPipePeer(process, func(handle windows.Handle) (pipePeer, error) {
		return processIdentity(handle, systemProcessSID)
	})
}

func systemProcessSID(process windows.Handle) (string, error) {
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return "", err
	}

	defer func() { _ = token.Close() }()

	if !localSystem(token) {
		return "", os.ErrPermission
	}

	return "S-1-5-18", nil
}

func InServiceSession() bool {
	var id uint32

	return localSystem(windows.GetCurrentProcessToken()) &&
		windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &id) == nil && id == 0
}
