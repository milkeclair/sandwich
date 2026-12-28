//go:build windows && amd64

package winconsole

import (
	"context"
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

const signInServiceImage = "SandwichSignInService.exe"
const signInCaptureImage = "SandwichSignInCapture.exe"

func OpenPhysicalSignInServiceImage() (*ConsoleImage, error) {
	return openConsoleImage(signInServiceImage)
}

func OpenPhysicalSignInCaptureImage() (*ConsoleImage, error) {
	return openConsoleImage(signInCaptureImage)
}

// PhysicalSignInListener はセッション0の監督サービスが用意する、映像受信専用の待ち受け。
type PhysicalSignInListener struct{ listener *ConsoleListener }

func ListenPhysicalSignIn() (*PhysicalSignInListener, error) {
	if !InPhysicalSignInServiceSession() {
		return nil, os.ErrPermission
	}
	path := newPipePath(signInPipePrefix)
	handle, err := createProtectedPipe(path, "D:P(A;;GA;;;SY)", windows.PIPE_ACCESS_INBOUND)
	if err != nil {
		return nil, err
	}
	return &PhysicalSignInListener{listener: &ConsoleListener{handle: handle, path: path}}, nil
}

func (listener *PhysicalSignInListener) Path() string { return listener.listener.Path() }
func (listener *PhysicalSignInListener) Close() error { return listener.listener.Close() }

// Accept は監督サービス自身が起動したキャプチャプロセスのハンドルを受け取る。
func (listener *PhysicalSignInListener) Accept(ctx context.Context, worker windows.Handle) (*PhysicalSignInPipe, error) {
	handle := listener.listener.take()
	if handle == 0 {
		return nil, os.ErrClosed
	}
	peer, err := pinPhysicalSignInPeer(worker, signInCaptureImage)
	if err != nil {
		_ = windows.CloseHandle(handle)
		return nil, err
	}
	if err := acceptLocalPipe(ctx, handle); err != nil {
		_ = peer.Close()
		_ = windows.CloseHandle(handle)
		return nil, err
	}
	return bindPhysicalSignInPipe(handle, peer, InPhysicalSignInServiceSession, peer.CheckClient)
}

// DialPhysicalSignInPipe は保護デスクトップ側が起動元の監督プロセスに接続する。
func DialPhysicalSignInPipe(path string, service windows.Handle) (*PhysicalSignInPipe, error) {
	if !validPipePath(path, signInPipePrefix) || !OnPhysicalSignInDesktop() {
		return nil, os.ErrPermission
	}
	peer, err := pinPhysicalSignInPeer(service, signInServiceImage)
	if err != nil {
		return nil, err
	}
	const access = windows.FILE_WRITE_DATA | windows.FILE_READ_ATTRIBUTES | windows.SYNCHRONIZE
	handle, err := dialLocalPipe(path, access)
	if err != nil {
		_ = peer.Close()
		return nil, err
	}
	checkService := func(pipe windows.Handle) bool {
		return peer.check(pipe, windows.GetNamedPipeServerProcessId, namedPipeServerScope, pipePeer.matchesService)
	}
	return bindPhysicalSignInPipe(handle, peer, OnPhysicalSignInDesktop, checkService)
}

// PhysicalSignInPipe は照合済みの方向限定パイプと、監視対象のプロセスを一緒に閉じる。
type PhysicalSignInPipe struct {
	*ConsolePipe
	peer *ConsolePeer
}

func (pipe *PhysicalSignInPipe) Close() error {
	return errors.Join(pipe.ConsolePipe.Close(), pipe.peer.Close())
}

func bindPhysicalSignInPipe(handle windows.Handle, peer *ConsolePeer, scope func() bool, check func(windows.Handle) bool) (*PhysicalSignInPipe, error) {
	pipe, err := bindScopedPipe(handle, check, scope)
	if err != nil {
		_ = peer.Close()
		return nil, err
	}
	return &PhysicalSignInPipe{ConsolePipe: pipe, peer: peer}, nil
}

func pinPhysicalSignInPeer(process windows.Handle, name string) (*ConsolePeer, error) {
	image, err := openConsoleImage(name)
	if err != nil {
		return nil, err
	}
	defer image.Close()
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
	defer token.Close()
	if !localSystem(token) {
		return "", os.ErrPermission
	}
	return "S-1-5-18", nil
}

func InPhysicalSignInServiceSession() bool {
	var id uint32
	return localSystem(windows.GetCurrentProcessToken()) &&
		windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &id) == nil && id == 0
}
