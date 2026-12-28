//go:build windows && amd64 && cgo

package signinagent

import (
	"context"
	"image"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
	"golang.org/x/sys/windows"
)

func captureConsent(ctx context.Context, args []string) error {
	launch, err := winconsole.ParsePhysicalConsentLaunch(args)
	if err != nil {
		return err
	}
	image, err := checkCaptureImage()
	if err != nil {
		return err
	}
	defer image.Close()
	service, err := winconsole.OpenLauncher(launch.Pipe)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(service)

	consent, err := winconsole.OpenConsentDesktop(launch.Logon)
	if err != nil {
		return err
	}
	defer consent.Close()
	pipe, err := winconsole.DialPhysicalConsentPipe(launch.Pipe.Path, service, consent)
	if err != nil {
		return err
	}
	return serveConsent(ctx, pipe, consent)
}

func serveConsent(ctx context.Context, pipe *winconsole.PhysicalDesktopPipe, consent *winconsole.ConsentDesktop) error {
	shown, ok := consent.Bounds()
	if !ok {
		_ = pipe.Close()
		return os.ErrPermission
	}

	visible := make(chan struct{})
	var first sync.Once
	return runDesktopWorker(ctx, pipe, func(run context.Context) error {
		return platform.StreamPhysicalConsent(run, consent, func(bounds image.Rectangle, frame *image.RGBA) error {
			if bounds != shown {
				return os.ErrPermission
			}
			if err := pipe.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
				return err
			}
			if err := capture.WriteLocalFrame(pipe, capture.Display{Bounds: bounds}, frame); err != nil {
				return err
			}
			first.Do(func() { close(visible) })
			return nil
		})
	}, func(run context.Context) error {
		select {
		case <-visible:
			return readConsentInput(run, pipe, consent, shown)
		case <-run.Done():
			return run.Err()
		}
	})
}

func readConsentInput(ctx context.Context, pipe *winconsole.PhysicalDesktopPipe, consent *winconsole.ConsentDesktop, shown image.Rectangle) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for ctx.Err() == nil {
		action, err := signininput.Read(pipe)
		if err != nil {
			return err
		}
		if err := input.ApplyPhysicalConsent(ctx, consent, shown, action, func() bool { return pipe.Check() == nil }); err != nil {
			return err
		}
	}
	return ctx.Err()
}
