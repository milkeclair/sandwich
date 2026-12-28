//go:build windows && amd64

package winconsole

import (
	"context"
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

const (
	loginServiceImage = "SandwichSignInService.exe"
	loginCaptureImage = "SandwichSignInCapture.exe"
)

func OpenServiceImage() (*ConsoleImage, error) {
	return openConsoleImage(loginServiceImage)
}

func OpenCaptureImage() (*ConsoleImage, error) {
	return openConsoleImage(loginCaptureImage)
}

// PhysicalDesktopListener はセッション0の監督サービスが用意する映像と操作の待ち受け。
type PhysicalDesktopListener struct {
	listener *ConsoleListener
	scope    func() bool
}

func ListenConsoleLogin() (*PhysicalDesktopListener, error) {
	return listenPhysicalDesktop(loginPipePrefix, InServiceSession)
}

// ListenPhysicalConsent requires a separately approved UAC connection in the same physical logon.
func ListenPhysicalConsent(logon PhysicalLogon, approved func() bool) (*PhysicalDesktopListener, error) {
	if approved == nil {
		return nil, os.ErrPermission
	}

	return listenPhysicalDesktop(consentPipePrefix, func() bool {
		if !approved() || !InServiceSession() {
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

	handle, err := createProtectedPipe(path, "D:P(A;;GA;;;SY)")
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

	peer, err := pinLoginPeer(worker, loginCaptureImage)
	if err != nil {
		_ = windows.CloseHandle(handle)

		return nil, err
	}

	if err := acceptLocalPipe(ctx, handle); err != nil {
		_ = peer.Close()
		_ = windows.CloseHandle(handle)

		return nil, err
	}

	return peer.bindDesktop(handle, pipePolicy{scope: listener.scope, check: peer.CheckClient})
}

// DialLoginPipe は保護デスクトップ側が起動元の監督プロセスに接続する。
func DialLoginPipe(path string, service windows.Handle) (*PhysicalDesktopPipe, error) {
	return dialPhysicalDesktop(desktopRoute{path: path, service: service, prefix: loginPipePrefix, scope: OnLoginDesktop})
}

type ConsentRoute struct {
	Path    string
	Service windows.Handle
	Desktop *ConsentDesktop
}

func DialConsentPipe(route ConsentRoute) (*PhysicalDesktopPipe, error) {
	consent := route.Desktop
	if consent == nil {
		return nil, os.ErrPermission
	}

	return dialPhysicalDesktop(desktopRoute{path: route.Path, service: route.Service, prefix: consentPipePrefix, scope: consent.Active})
}

type desktopRoute struct {
	path, prefix string
	service      windows.Handle
	scope        func() bool
}

func dialPhysicalDesktop(route desktopRoute) (*PhysicalDesktopPipe, error) {
	path, service, prefix, scope := route.path, route.service, route.prefix, route.scope
	if !validPipePath(path, prefix) || !scope() {
		return nil, os.ErrPermission
	}

	peer, err := pinLoginPeer(service, loginServiceImage)
	if err != nil {
		return nil, err
	}

	handle, err := dialLocalPipe(path, pipeClientAccess)
	if err != nil {
		_ = peer.Close()

		return nil, err
	}

	checkService := func(pipe windows.Handle) bool {
		return peer.check(pipe, pipeIdentity{lookup: windows.GetNamedPipeServerProcessId, scope: pipeServerScope, matches: pipePeer.matchesService})
	}

	return peer.bindDesktop(handle, pipePolicy{scope: scope, check: checkService})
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

func (peer *ConsolePeer) bindDesktop(handle windows.Handle, policy pipePolicy) (*PhysicalDesktopPipe, error) {
	pipe, err := bindScopedPipe(handle, policy)
	if err != nil {
		_ = peer.Close()

		return nil, err
	}

	return &PhysicalDesktopPipe{ConsolePipe: pipe, peer: peer}, nil
}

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
