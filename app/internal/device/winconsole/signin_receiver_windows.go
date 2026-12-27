//go:build windows && amd64

package winconsole

import (
	"context"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const signInReceiverPath = `\\.\pipe\sandwich-signin-receiver`
const signInReceiverAccess = windows.FILE_READ_DATA | windows.FILE_READ_ATTRIBUTES | windows.READ_CONTROL | windows.SYNCHRONIZE

// AcceptSignInReceiver は管理者が指定した受信アカウントのバッチプロセスに映像を渡す。
func AcceptSignInReceiver(ctx context.Context, owner *windows.SID) (*PhysicalSignInPipe, error) {
	if !InPhysicalSignInServiceSession() || owner == nil || !owner.IsValid() {
		return nil, os.ErrPermission
	}
	dacl := fmt.Sprintf("O:SYD:P(A;;GA;;;SY)(A;;%#x;;;%s)", signInReceiverAccess, owner.String())
	handle, err := createProtectedPipe(signInReceiverPath, dacl, windows.PIPE_ACCESS_OUTBOUND)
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
	return bindPhysicalSignInPipe(handle, peer, InPhysicalSignInServiceSession, func(pipe windows.Handle) bool {
		return peer.check(pipe, windows.GetNamedPipeClientProcessId, namedPipeClientScope, pipePeer.matchesService)
	})
}

func pinSignInReceiver(pipe windows.Handle, owner *windows.SID) (*ConsolePeer, error) {
	var pid uint32
	if windows.GetNamedPipeClientProcessId(pipe, &pid) != nil || pid == 0 {
		return nil, os.ErrPermission
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return nil, os.ErrPermission
	}
	defer windows.CloseHandle(process)
	image, err := OpenConsoleHost()
	if err != nil {
		return nil, err
	}
	defer image.Close()
	if !image.MatchesProcess(process) || !isSignInReceiver(process, owner) {
		return nil, os.ErrPermission
	}
	return PinConsolePeer(process)
}

func isSignInReceiver(process windows.Handle, owner *windows.SID) bool {
	var token windows.Token
	if windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token) != nil {
		return false
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil || user == nil || user.User.Sid == nil || !user.User.Sid.Equals(owner) {
		return false
	}

	var elevated, size uint32
	const length = uint32(unsafe.Sizeof(elevated))
	if windows.GetTokenInformation(token, windows.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), length, &size) != nil || size != length || elevated != 0 {
		return false
	}
	groups, err := token.GetTokenGroups()
	if err != nil || groups == nil {
		return false
	}
	for _, group := range groups.AllGroups() {
		if group.Sid != nil && group.Attributes&windows.SE_GROUP_ENABLED != 0 && group.Sid.IsWellKnown(windows.WinBatchSid) {
			return true
		}
	}
	return false
}
