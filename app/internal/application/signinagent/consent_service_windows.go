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
)

// OpenConsentReceiver is called by the elevated console helper for its already approved share.
func OpenConsentReceiver(ctx context.Context, logon winconsole.PhysicalLogon, share string) (*winconsole.ConsolePipe, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	pipe, err := winconsole.DialPhysicalConsentReceiver(logon)
	if err != nil {
		return nil, err
	}

	stop := context.AfterFunc(ctx, func() { _ = pipe.Close() })
	defer stop()

	if err := pipe.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
		_ = pipe.Close()

		return nil, err
	}

	if err := WriteConsentRequest(pipe, share); err != nil {
		_ = pipe.Close()

		return nil, err
	}

	if err := pipe.SetWriteDeadline(time.Time{}); err != nil {
		_ = pipe.Close()

		return nil, err
	}

	if err := ctx.Err(); err != nil {
		_ = pipe.Close()

		return nil, err
	}

	return pipe, nil
}

func (service *signInService) serveConsent(ctx context.Context) error {
	for ctx.Err() == nil {
		receiver, logon, err := winconsole.AcceptConsentReceiver(ctx, service.owner)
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

		serveConsentReceiver(ctx, receiver, logon)
	}

	return nil
}

func serveConsentReceiver(ctx context.Context, receiver *winconsole.PhysicalDesktopPipe, logon winconsole.PhysicalLogon) {
	defer func() { _ = receiver.Close() }()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { _ = receiver.Close() })
	defer stop()

	if err := receiver.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return
	}

	if _, err := ReadConsentRequest(receiver); err != nil {
		return
	}

	if err := receiver.SetDeadline(time.Time{}); err != nil {
		return
	}

	ready := make(chan io.Writer, 1)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		defer cancel()
		forwardConsentInput(receiver, ready)
	}()
	defer func() { _ = receiver.Close(); <-finished }()

	stream, err := LaunchConsentCapture(ctx, logon, func() bool { return ctx.Err() == nil && receiver.Check() == nil })
	if err != nil {
		return
	}

	defer func() { _ = stream.Close() }()
	ready <- stream
	_, _ = io.Copy(signInReceiverWriter{receiver}, stream)
}

func forwardConsentInput(receiver io.Reader, ready <-chan io.Writer) {
	var worker io.Writer

	for {
		action, err := signininput.Read(receiver)
		if err != nil {
			return
		}

		if worker == nil {
			select {
			case worker = <-ready:
			default:
				continue
			}
		}

		if err := signininput.Write(worker, action); err != nil {
			return
		}
	}
}
