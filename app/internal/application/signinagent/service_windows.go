//go:build windows && amd64

package signinagent

import (
	"context"
	"errors"
	"io"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

// RunService は SCM に登録した受信アカウントにだけ、物理サインインの画面取得を提供する。
func RunService(args []string) error {
	if len(args) != 1 || !winconsole.InServiceSession() {
		return os.ErrPermission
	}

	owner, err := windows.StringToSid(args[0])
	if err != nil {
		return err
	}

	if owner.IsWellKnown(windows.WinLocalSystemSid) || owner.IsWellKnown(windows.WinLocalServiceSid) || owner.IsWellKnown(windows.WinNetworkServiceSid) {
		return os.ErrInvalid
	}

	if _, _, kind, err := owner.LookupAccount(""); err != nil || kind != windows.SidTypeUser {
		return os.ErrInvalid
	}

	return svc.Run(winconsole.LoginServiceName, &signInService{owner: owner})
}

type signInService struct{ owner *windows.SID }

// Execute implements svc.Handler, whose three parameters are supplied by the Windows service dispatcher.
func (service *signInService) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}

	image, err := winconsole.OpenServiceImage()
	if err != nil {
		return false, uint32(windows.ERROR_ACCESS_DENIED)
	}

	defer func() { _ = image.Close() }()

	if !image.MatchesProcess(windows.CurrentProcess()) {
		return false, uint32(windows.ERROR_ACCESS_DENIED)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- service.serveRecovery(ctx) }()
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for {
		select {
		case err := <-done:
			return false, serviceExitCode(err)
		case request, open := <-requests:
			if !open || request.Cmd == svc.Stop || request.Cmd == svc.Shutdown {
				status <- svc.Status{State: svc.StopPending}
				cancel()

				return false, serviceExitCode(<-done)
			}

			if request.Cmd == svc.Interrogate {
				status <- request.CurrentStatus
			}
		}
	}
}

func serviceExitCode(err error) uint32 {
	if err != nil {
		return uint32(windows.ERROR_GEN_FAILURE)
	}

	return 0
}

func (service *signInService) serveRecovery(ctx context.Context) error {
	return watchDesktopEndpoints(ctx, service.serve, service.serveConsent)
}

func (service *signInService) serve(ctx context.Context) error {
	for ctx.Err() == nil {
		receiver, err := winconsole.AcceptLoginReceiver(ctx, service.owner)
		if ctx.Err() != nil {
			if receiver != nil {
				_ = receiver.Close()
			}

			return nil
		}

		if err != nil {
			if errors.Is(err, os.ErrPermission) || errors.Is(err, context.DeadlineExceeded) {
				continue
			}

			return err
		}

		serveLoginReceiver(ctx, receiver)
	}

	return nil
}

func serveLoginReceiver(ctx context.Context, receiver *winconsole.PhysicalDesktopPipe) {
	defer func() { _ = receiver.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = receiver.Close() })
	defer stop()

	stream, err := LaunchCapture(ctx)
	if err != nil {
		return
	}

	defer func() { _ = stream.Close() }()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		defer func() { _ = stream.Close() }()
		forwardLoginInput(receiver, stream)
	}()
	_, _ = io.Copy(loginInputWriter{receiver}, stream)
	_ = receiver.Close()
	<-finished
}

func forwardLoginInput(receiver io.Reader, worker io.Writer) {
	for {
		action, err := signininput.Read(receiver)
		if err != nil {
			return
		}

		if err := signininput.Write(worker, action); err != nil {
			return
		}
	}
}

type loginInputWriter struct {
	receiver *winconsole.PhysicalDesktopPipe
}

func (writer loginInputWriter) Write(frame []byte) (int, error) {
	if err := writer.receiver.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return 0, err
	}

	return writer.receiver.Write(frame)
}
