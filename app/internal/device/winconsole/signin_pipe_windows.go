//go:build windows && amd64

package winconsole

import (
	"context"
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

const (
	signInServiceImage = "SandwichSignInService.exe"
	signInCaptureImage = "SandwichSignInCapture.exe"
)

func OpenPhysicalSignInServiceImage() (*ConsoleImage, error) {
	return openConsoleImage(signInServiceImage)
}

func OpenPhysicalSignInCaptureImage() (*ConsoleImage, error) {
	return openConsoleImage(signInCaptureImage)
}

// PhysicalDesktopListener はセッション0の監督サービスが用意する映像と操作の待ち受け。
type PhysicalDesktopListener struct {
	listener *ConsoleListener
	scope    func() bool
}

func ListenPhysicalSignIn() (*PhysicalDesktopListener, error) {
	return listenPhysicalDesktop(signInPipePrefix, InPhysicalSignInServiceSession)
}

// ListenPhysicalConsent requires a separately approved UAC connection in the same physical logon.
func ListenPhysicalConsent(logon PhysicalLogon, approved func() bool) (*PhysicalDesktopListener, error) {
	if approved == nil {
		return nil, os.ErrPermission
	}

	return listenPhysicalDesktop(consentPipePrefix, func() bool {
		if !approved() || !InPhysicalSignInServiceSession() {
			return false
		}

		current, ok := CurrentPhysicalLogon()

		return logon.Matches(current, ok)
	})
}

func listenPhysicalDesktop(prefix string, scope func() bool) (*PhysicalDesktopListener, error) {
	if !scope() {
		return nil, os.ErrPermission
	}

	path := newPipePath(prefix)

	handle, err := createProtectedPipe(path, "D:P(A;;GA;;;SY)", windows.PIPE_ACCESS_DUPLEX)
	if err != nil {
		return nil, err
	}

	return &PhysicalDesktopListener{listener: &ConsoleListener{handle: handle, path: path}, scope: scope}, nil
}

func (listener *PhysicalDesktopListener) Path() string { return listener.listener.Path() }
func (listener *PhysicalDesktopListener) Close() error { return listener.listener.Close() }

// Accept は監督サービス自身が起動したキャプチャプロセスのハンドルを受け取る。
func (listener *PhysicalDesktopListener) Accept(ctx context.Context, worker windows.Handle) (*PhysicalDesktopPipe, error) {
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

	return bindPhysicalDesktopPipe(handle, peer, listener.scope, peer.CheckClient)
}

// DialPhysicalSignInPipe は保護デスクトップ側が起動元の監督プロセスに接続する。
func DialPhysicalSignInPipe(path string, service windows.Handle) (*PhysicalDesktopPipe, error) {
	return dialPhysicalDesktop(path, service, signInPipePrefix, OnPhysicalSignInDesktop)
}

func DialPhysicalConsentPipe(path string, service windows.Handle, consent *ConsentDesktop) (*PhysicalDesktopPipe, error) {
	if consent == nil {
		return nil, os.ErrPermission
	}

	return dialPhysicalDesktop(path, service, consentPipePrefix, consent.Active)
}

func dialPhysicalDesktop(path string, service windows.Handle, prefix string, scope func() bool) (*PhysicalDesktopPipe, error) {
	if !validPipePath(path, prefix) || !scope() {
		return nil, os.ErrPermission
	}

	peer, err := pinPhysicalSignInPeer(service, signInServiceImage)
	if err != nil {
		return nil, err
	}

	handle, err := dialLocalPipe(path, pipeClientAccess)
	if err != nil {
		_ = peer.Close()

		return nil, err
	}

	checkService := func(pipe windows.Handle) bool {
		return peer.check(pipe, windows.GetNamedPipeServerProcessId, namedPipeServerScope, pipePeer.matchesService)
	}

	return bindPhysicalDesktopPipe(handle, peer, scope, checkService)
}

// PhysicalDesktopPipe は照合済みのパイプと、監視対象のプロセスを一緒に閉じる。
type PhysicalDesktopPipe struct {
	*ConsolePipe
	peer *ConsolePeer
}

func (pipe *PhysicalDesktopPipe) Close() error {
	return errors.Join(pipe.ConsolePipe.Close(), pipe.peer.Close())
}

// Check revalidates the desktop scope and the peer before a protected action.
func (pipe *PhysicalDesktopPipe) Check() error { return pipe.verify() }

func bindPhysicalDesktopPipe(handle windows.Handle, peer *ConsolePeer, scope func() bool, check func(windows.Handle) bool) (*PhysicalDesktopPipe, error) {
	pipe, err := bindScopedPipe(handle, check, scope)
	if err != nil {
		_ = peer.Close()

		return nil, err
	}

	return &PhysicalDesktopPipe{ConsolePipe: pipe, peer: peer}, nil
}

func pinPhysicalSignInPeer(process windows.Handle, name string) (*ConsolePeer, error) {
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

func InPhysicalSignInServiceSession() bool {
	var id uint32

	return localSystem(windows.GetCurrentProcessToken()) &&
		windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &id) == nil && id == 0
}
