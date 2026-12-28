//go:build windows && amd64

package winconsole

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func ListenBroker(ctx context.Context) (*ConsolePipe, windows.Handle, error) {
	if !windows.GetCurrentProcessToken().IsElevated() || !OnDefaultDesktop() {
		return nil, 0, os.ErrPermission
	}

	owner, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, 0, err
	}

	dacl := fmt.Sprintf("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;%#x;;;%s)", pipeClientAccess, owner.User.Sid)

	handle, err := createProtectedPipe(brokerPath(), dacl)
	if err != nil {
		return nil, 0, err
	}

	if err := connectLocalPipe(ctx, handle); err != nil {
		_ = windows.CloseHandle(handle)

		return nil, 0, err
	}

	return connectBroker(handle, brokerEndpoint{OpenConsoleHost, windows.GetNamedPipeClientProcessId, false})
}

func DialBroker() (*ConsolePipe, windows.Handle, error) {
	if !OnDefaultDesktop() || windows.GetCurrentProcessToken().IsElevated() {
		return nil, 0, os.ErrPermission
	}

	handle, err := dialLocalPipe(brokerPath(), pipeClientAccess)
	if err != nil {
		return nil, 0, err
	}

	return connectBroker(handle, brokerEndpoint{OpenConsoleHelper, windows.GetNamedPipeServerProcessId, true})
}

type brokerEndpoint struct {
	image    func() (*ConsoleImage, error)
	pid      func(windows.Handle, *uint32) error
	elevated bool
}

func brokerPath() string {
	return fmt.Sprintf(`\\.\pipe\sandwich-administration-%d`, windows.WTSGetActiveConsoleSessionId())
}

func connectBroker(handle windows.Handle, endpoint brokerEndpoint) (*ConsolePipe, windows.Handle, error) {
	peer, err := openBrokerPeer(handle, endpoint)
	if err != nil {
		_ = windows.CloseHandle(handle)

		return nil, 0, err
	}

	if err := verifyBrokerPeer(peer, endpoint); err != nil {
		_ = windows.CloseHandle(peer)
		_ = windows.CloseHandle(handle)

		return nil, 0, err
	}

	return endpoint.bind(handle, peer)
}

func (endpoint brokerEndpoint) bind(handle, peer windows.Handle) (*ConsolePipe, windows.Handle, error) {
	pid, err := windows.GetProcessId(peer)
	if err != nil {
		_ = windows.CloseHandle(peer)
		_ = windows.CloseHandle(handle)

		return nil, 0, err
	}

	pipe, err := bindConsolePipe(handle, func(pipe windows.Handle) bool {
		var current uint32

		return processAlive(peer) && endpoint.pid(pipe, &current) == nil && current == pid
	})
	if err != nil {
		_ = windows.CloseHandle(peer)

		return nil, 0, err
	}

	return pipe, peer, nil
}

func openBrokerPeer(handle windows.Handle, endpoint brokerEndpoint) (windows.Handle, error) {
	var pid uint32

	if endpoint.pid(handle, &pid) != nil || pid == 0 {
		return 0, os.ErrPermission
	}

	return windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
}

func verifyBrokerPeer(peer windows.Handle, endpoint brokerEndpoint) error {
	image, err := endpoint.image()
	if err != nil {
		return err
	}

	defer func() { _ = image.Close() }()

	if !image.MatchesProcess(peer) || !sameBrokerOwner(peer, endpoint.elevated) {
		return os.ErrPermission
	}

	return nil
}

func sameBrokerOwner(peer windows.Handle, elevated bool) bool {
	pid, err := windows.GetProcessId(peer)
	if err != nil {
		return false
	}

	var session uint32

	if windows.ProcessIdToSessionId(pid, &session) != nil || !sameConsole(session, windows.WTSGetActiveConsoleSessionId()) {
		return false
	}

	var token windows.Token

	if windows.OpenProcessToken(peer, windows.TOKEN_QUERY, &token) != nil {
		return false
	}

	defer func() { _ = token.Close() }()

	self, selfErr := windows.GetCurrentProcessToken().GetTokenUser()
	other, otherErr := token.GetTokenUser()

	return selfErr == nil && otherErr == nil && self.User.Sid.Equals(other.User.Sid) && token.IsElevated() == elevated
}
