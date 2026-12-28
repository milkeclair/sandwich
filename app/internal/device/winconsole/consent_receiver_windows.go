//go:build windows && amd64

package winconsole

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

const consentReceiverPath = `\\.\pipe\sandwich-consent-receiver`

// DialConsentReceiver opens the supervision path from the elevated console helper.
func DialConsentReceiver(logon PhysicalLogon) (*ConsolePipe, error) {
	self := windows.CurrentProcess()
	if !windows.GetCurrentProcessToken().IsElevated() || !isConsentSession(self, logon) {
		return nil, os.ErrPermission
	}

	image, err := OpenConsoleHelper()
	if err != nil {
		return nil, err
	}

	defer func() { _ = image.Close() }()

	if !image.MatchesProcess(self) {
		return nil, os.ErrPermission
	}

	return dialSupervisorPipe(consentReceiverPath, func() bool { return isConsentSession(self, logon) })
}

// AcceptConsentReceiver allows only the installed, elevated helper for the configured owner.
func AcceptConsentReceiver(ctx context.Context, owner *windows.SID) (*PhysicalDesktopPipe, PhysicalLogon, error) {
	if !InServiceSession() || owner == nil || !owner.IsValid() {
		return nil, PhysicalLogon{}, os.ErrPermission
	}

	dacl := fmt.Sprintf("O:SYD:P(A;;GA;;;SY)(A;;%#x;;;BA)", loginReceiverAccess)

	handle, err := createProtectedPipe(consentReceiverPath, dacl)
	if err != nil {
		return nil, PhysicalLogon{}, err
	}

	if err := acceptLocalPipe(ctx, handle); err != nil {
		_ = windows.CloseHandle(handle)

		return nil, PhysicalLogon{}, err
	}

	return bindConsentReceiver(handle, owner)
}

func bindConsentReceiver(handle windows.Handle, owner *windows.SID) (*PhysicalDesktopPipe, PhysicalLogon, error) {
	logon, known := CurrentPhysicalLogon()
	if !known {
		_ = windows.CloseHandle(handle)

		return nil, PhysicalLogon{}, os.ErrPermission
	}

	peer, err := pinConsentReceiver(handle, consentOwner{sid: owner, logon: logon})
	if err != nil {
		_ = windows.CloseHandle(handle)

		return nil, PhysicalLogon{}, err
	}

	pipe, err := peer.bindDesktop(handle, pipePolicy{check: peer.CheckClient, scope: func() bool {
		current, known := CurrentPhysicalLogon()

		return InServiceSession() && logon.Matches(current, known)
	}})
	if err != nil {
		return nil, PhysicalLogon{}, err
	}

	return pipe, logon, nil
}

type consentOwner struct {
	sid   *windows.SID
	logon PhysicalLogon
}

func pinConsentReceiver(pipe windows.Handle, scope consentOwner) (*ConsolePeer, error) {
	owner, logon := scope.sid, scope.logon

	process, err := openPipeClient(pipe)
	if err != nil {
		return nil, os.ErrPermission
	}

	defer func() { _ = windows.CloseHandle(process) }()

	image, err := OpenConsoleHelper()
	if err != nil {
		return nil, err
	}

	defer func() { _ = image.Close() }()

	if !image.MatchesProcess(process) || !isConsentSession(process, logon) || !elevatedConsentOwner(process, owner) {
		return nil, os.ErrPermission
	}

	return PinConsolePeer(process)
}

func isConsentSession(process windows.Handle, logon PhysicalLogon) bool {
	pid, err := windows.GetProcessId(process)
	if err != nil || pid == 0 || !processAlive(process) {
		return false
	}

	var session uint32
	if windows.ProcessIdToSessionId(pid, &session) != nil || session != logon.Session {
		return false
	}

	current, known := CurrentPhysicalLogon()

	return logon.Matches(current, known)
}

func elevatedConsentOwner(process windows.Handle, owner *windows.SID) bool {
	var token windows.Token
	if windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token) != nil {
		return false
	}

	defer func() { _ = token.Close() }()
	user, err := token.GetTokenUser()

	return err == nil && user != nil && user.User.Sid != nil && user.User.Sid.Equals(owner) && token.IsElevated()
}
