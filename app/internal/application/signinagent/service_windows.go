//go:build windows && amd64

package signinagent

import (
	"context"
	"errors"
	"io"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

// RunService は SCM に登録した受信アカウントにだけ、物理サインインの画面取得を提供する。
func RunService(args []string) error {
	if len(args) != 1 || !winconsole.InPhysicalSignInServiceSession() {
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

	return svc.Run(winconsole.PhysicalSignInServiceName, &signInService{owner: owner})
}

type signInService struct{ owner *windows.SID }

func (service *signInService) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}

	image, err := winconsole.OpenPhysicalSignInServiceImage()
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
	go func() { done <- service.serveRecoveryAndConsent(ctx) }()
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}

	for {
		select {
		case err := <-done:
			if err != nil {
				return false, uint32(windows.ERROR_GEN_FAILURE)
			}

			return false, 0
		case request, open := <-requests:
			if !open || request.Cmd == svc.Stop || request.Cmd == svc.Shutdown {
				status <- svc.Status{State: svc.StopPending}
				cancel()
				_ = <-done

				return false, 0
			}

			if request.Cmd == svc.Interrogate {
				status <- request.CurrentStatus
			}
		}
	}
}

func (service *signInService) serveRecoveryAndConsent(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	consentDone := make(chan error, 1)
	go func() { consentDone <- service.serveConsent(ctx) }()
	err := service.serve(ctx)
	cancel()

	return errors.Join(err, <-consentDone)
}

func (service *signInService) serve(ctx context.Context) error {
	for ctx.Err() == nil {
		receiver, err := winconsole.AcceptSignInReceiver(ctx, service.owner)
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

		serveSignInReceiver(ctx, receiver)
	}

	return nil
}

func serveSignInReceiver(ctx context.Context, receiver *winconsole.PhysicalDesktopPipe) {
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
		forwardSignInInput(receiver, stream)
	}()
	_, _ = io.Copy(signInReceiverWriter{receiver}, stream)
	_ = receiver.Close()
	<-finished
}

func forwardSignInInput(receiver io.Reader, worker io.Writer) {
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

type signInReceiverWriter struct {
	receiver *winconsole.PhysicalDesktopPipe
}

func (writer signInReceiverWriter) Write(data []byte) (int, error) {
	if err := writer.receiver.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		return 0, err
	}

	return writer.receiver.Write(data)
}
