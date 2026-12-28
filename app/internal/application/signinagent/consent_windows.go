//go:build windows && amd64 && cgo

package signinagent

import (
	"context"
	"errors"
	"image"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"golang.org/x/sys/windows"
)

func captureConsent(ctx context.Context, args []string) error {
	launch, err := winconsole.ParseConsentLaunch(args)
	if err != nil {
		return err
	}

	return withCaptureService(launch.Pipe, func(service windows.Handle) error {
		return captureServiceConsent(ctx, launch, service)
	})
}

func captureServiceConsent(ctx context.Context, launch winconsole.ConsentLaunch, service windows.Handle) (result error) {
	consent, err := waitForConsent(ctx, launch.Logon)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := consent.Close(); closeErr != nil {
			result = errors.Join(result, closeErr)
		}
	}()

	pipe, err := winconsole.DialConsentPipe(winconsole.ConsentRoute{Path: launch.Pipe.Path, Service: service, Desktop: consent})
	if err != nil {
		return err
	}

	return serveConsent(ctx, pipe, consent)
}

func waitForConsent(parent context.Context, logon winconsole.PhysicalLogon) (*winconsole.ConsentDesktop, error) {
	const timeout = 5 * time.Second
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	const interval = 80 * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		current, known := winconsole.CurrentPhysicalLogon()
		if !logon.Matches(current, known) {
			return nil, os.ErrPermission
		}

		consent, err := winconsole.OpenConsentDesktop(logon)
		if !errors.Is(err, os.ErrPermission) {
			return consent, err
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}

	return nil, ctx.Err()
}

func serveConsent(ctx context.Context, pipe *winconsole.PhysicalDesktopPipe, consent *winconsole.ConsentDesktop) error {
	shown, ok := consent.Bounds()
	if !ok {
		_ = pipe.Close()

		return os.ErrPermission
	}

	visible := make(chan struct{})
	publish := sync.OnceFunc(func() { close(visible) })

	return runDesktopWorker(ctx, pipe, desktopTasks{video: func(run context.Context) error {
		return platform.StreamPhysicalConsent(run, consent, func(bounds image.Rectangle, frame *image.RGBA) error {
			if bounds != shown {
				return os.ErrPermission
			}

			if err := pipe.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
				return err
			}

			if err := capture.WriteLocalFrame(pipe, capture.LocalFrame{Display: capture.Display{Bounds: bounds}, Pixels: frame}); err != nil {
				return err
			}

			publish()

			return nil
		})
	}, input: func(run context.Context) error {
		select {
		case <-visible:
			return readConsentInput(run, pipe, input.ConsentInput{Desktop: consent, Shown: shown, Approved: func() bool { return pipe.Check() == nil }})
		case <-run.Done():
			return run.Err()
		}
	}})
}

func readConsentInput(ctx context.Context, pipe *winconsole.PhysicalDesktopPipe, scope input.ConsentInput) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for ctx.Err() == nil {
		action, err := signininput.Read(pipe)
		if err != nil {
			return err
		}

		if err := scope.Apply(ctx, action); err != nil {
			return err
		}
	}

	return ctx.Err()
}
