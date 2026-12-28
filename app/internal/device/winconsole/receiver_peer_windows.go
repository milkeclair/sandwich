//go:build windows && amd64

package winconsole

import (
	"os"

	"golang.org/x/sys/windows"
)

func pinLoginReceiver(pipe windows.Handle, owner *windows.SID) (*ConsolePeer, error) {
	process, err := openPipeClient(pipe)
	if err != nil {
		return nil, os.ErrPermission
	}

	defer func() { _ = windows.CloseHandle(process) }()

	image, err := OpenConsoleHost()
	if err != nil {
		return nil, err
	}

	defer func() { _ = image.Close() }()

	if !image.MatchesProcess(process) || !isLoginReceiver(process, owner) {
		return nil, os.ErrPermission
	}

	return PinConsolePeer(process)
}

func openPipeClient(pipe windows.Handle) (windows.Handle, error) {
	var pid uint32
	if windows.GetNamedPipeClientProcessId(pipe, &pid) != nil || pid == 0 {
		return 0, os.ErrPermission
	}

	return windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
}

func isLoginReceiver(process windows.Handle, owner *windows.SID) bool {
	var token windows.Token
	if windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token) != nil {
		return false
	}

	defer func() { _ = token.Close() }()

	user, err := token.GetTokenUser()
	if err != nil || user == nil || user.User.Sid == nil || !user.User.Sid.Equals(owner) {
		return false
	}

	return IsBatchToken(token)
}
