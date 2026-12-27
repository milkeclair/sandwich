//go:build windows && amd64

package winconsole

import (
	"context"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	signInReceiverPath   = `\\.\pipe\sandwich-signin-receiver`
	signInReceiverAccess = windows.FILE_READ_DATA | windows.FILE_WRITE_DATA | windows.FILE_READ_ATTRIBUTES | windows.READ_CONTROL | windows.SYNCHRONIZE
)

// PhysicalSignInServiceName は SCM が監督サービスのプロセスを照合するための名前。
const PhysicalSignInServiceName = "SandwichSignIn"

// CheckPhysicalSignInService は接続を開かず、SCM で監督サービスの稼働を確認する。
func CheckPhysicalSignInService() error {
	_, err := runningSignInServicePID()

	return err
}

// DialPhysicalSignInReceiver は通常権限で動くバッチ版 Sandwich から、映像と入力のパイプを開く。
func DialPhysicalSignInReceiver() (*ConsolePipe, error) {
	if !inReceiverSession() || !IsReceiverBatchToken(windows.GetCurrentProcessToken()) {
		return nil, os.ErrPermission
	}

	image, err := OpenConsoleHost()
	if err != nil {
		return nil, err
	}

	defer func() { _ = image.Close() }()

	if !image.MatchesProcess(windows.CurrentProcess()) {
		return nil, os.ErrPermission
	}

	return dialSupervisorPipe(signInReceiverPath, inReceiverSession)
}

func dialSupervisorPipe(path string, scope func() bool) (*ConsolePipe, error) {
	registered, err := runningSignInServicePID()
	if err != nil {
		return nil, err
	}

	handle, err := dialLocalPipe(path, signInReceiverAccess)
	if err != nil {
		return nil, err
	}

	if !systemOwnsPipe(handle) {
		_ = windows.CloseHandle(handle)

		return nil, os.ErrPermission
	}

	return bindScopedPipe(handle, func(pipe windows.Handle) bool {
		var pid, session uint32
		if windows.GetNamedPipeServerProcessId(pipe, &pid) != nil {
			return false
		}

		ok, _, _ := namedPipeServerScope.Call(uintptr(pipe), uintptr(unsafe.Pointer(&session)))

		return ok != 0 && matchesRegisteredService(pid, registered, session)
	}, scope)
}

func runningSignInServicePID() (uint32, error) {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return 0, err
	}

	defer func() { _ = windows.CloseServiceHandle(manager) }()
	name := windows.StringToUTF16Ptr(PhysicalSignInServiceName)

	service, err := windows.OpenService(manager, name, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return 0, err
	}

	defer func() { _ = windows.CloseServiceHandle(service) }()
	var status windows.SERVICE_STATUS_PROCESS

	var size uint32
	if err := windows.QueryServiceStatusEx(service, windows.SC_STATUS_PROCESS_INFO,
		(*byte)(unsafe.Pointer(&status)), uint32(unsafe.Sizeof(status)), &size); err != nil {
		return 0, err
	}

	if status.CurrentState != windows.SERVICE_RUNNING || status.ProcessId == 0 {
		return 0, os.ErrNotExist
	}

	return status.ProcessId, nil
}

func systemOwnsPipe(pipe windows.Handle) bool {
	descriptor, err := windows.GetSecurityInfo(pipe, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil || descriptor == nil {
		return false
	}

	owner, _, err := descriptor.Owner()

	return err == nil && owner != nil && owner.IsWellKnown(windows.WinLocalSystemSid)
}

func inReceiverSession() bool {
	var id uint32

	return windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &id) == nil && id == 0
}

// AcceptSignInReceiver は管理者が指定した受信アカウントのバッチプロセスに映像を渡す。
func AcceptSignInReceiver(ctx context.Context, owner *windows.SID) (*PhysicalDesktopPipe, error) {
	if !InPhysicalSignInServiceSession() || owner == nil || !owner.IsValid() {
		return nil, os.ErrPermission
	}

	dacl := fmt.Sprintf("O:SYD:P(A;;GA;;;SY)(A;;%#x;;;%s)", signInReceiverAccess, owner.String())

	handle, err := createProtectedPipe(signInReceiverPath, dacl, windows.PIPE_ACCESS_DUPLEX)
	if err != nil {
		return nil, err
	}

	if err := acceptLocalPipe(ctx, handle); err != nil {
		_ = windows.CloseHandle(handle)

		return nil, err
	}

	peer, err := pinSignInReceiver(handle, owner)
	if err != nil {
		_ = windows.CloseHandle(handle)

		return nil, err
	}

	return bindPhysicalDesktopPipe(handle, peer, InPhysicalSignInServiceSession, func(pipe windows.Handle) bool {
		return peer.check(pipe, windows.GetNamedPipeClientProcessId, namedPipeClientScope, pipePeer.matchesService)
	})
}

func pinSignInReceiver(pipe windows.Handle, owner *windows.SID) (*ConsolePeer, error) {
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

	if !image.MatchesProcess(process) || !isSignInReceiver(process, owner) {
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

func isSignInReceiver(process windows.Handle, owner *windows.SID) bool {
	var token windows.Token
	if windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token) != nil {
		return false
	}

	defer func() { _ = token.Close() }()

	user, err := token.GetTokenUser()
	if err != nil || user == nil || user.User.Sid == nil || !user.User.Sid.Equals(owner) {
		return false
	}

	return IsReceiverBatchToken(token)
}
