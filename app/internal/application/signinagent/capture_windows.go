//go:build windows && amd64 && cgo

package signinagent

import (
	"context"
	"errors"
	"os"
	"runtime"
	"slices"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
	"golang.org/x/sys/windows"
)

// Capture は署名済みの監督サービスに、物理コンソールのサインイン映像を渡す。
func Capture(ctx context.Context, args []string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := ctx.Err(); err != nil {
		return err
	}

	if len(args) != 0 && args[0] == winconsole.PhysicalConsentFlag {
		return captureConsent(ctx, args[1:])
	}

	if !winconsole.OnPhysicalSignInDesktop() {
		return os.ErrPermission
	}

	launch, err := winconsole.ParsePhysicalSignInLaunch(args)
	if err != nil {
		return err
	}

	return withCaptureService(launch, func(service windows.Handle) error {
		pipe, err := winconsole.DialPhysicalSignInPipe(launch.Path, service)
		if err != nil {
			return err
		}

		return captureAndInput(ctx, pipe)
	})
}

func withCaptureService(launch winconsole.PipeLaunch, serve func(windows.Handle) error) (result error) {
	image, err := checkCaptureImage()
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := image.Close(); closeErr != nil {
			result = errors.Join(result, closeErr)
		}
	}()

	service, err := winconsole.OpenLauncher(launch)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := windows.CloseHandle(service); closeErr != nil {
			result = errors.Join(result, closeErr)
		}
	}()

	return serve(service)
}

func checkCaptureImage() (*winconsole.ConsoleImage, error) {
	image, err := winconsole.OpenPhysicalSignInCaptureImage()
	if err != nil {
		return nil, err
	}

	if !image.MatchesProcess(windows.CurrentProcess()) {
		_ = image.Close()

		return nil, os.ErrPermission
	}

	return image, nil
}

func captureAndInput(ctx context.Context, pipe *winconsole.PhysicalDesktopPipe) error {
	ready := make(chan capture.Display, 1)
	var first sync.Once

	return runDesktopWorker(ctx, pipe, func(run context.Context) error {
		return platform.WritePhysicalSignInFrames(run, pipe, func(display capture.Display) {
			first.Do(func() { ready <- display })
		})
	}, func(run context.Context) error {
		select {
		case display := <-ready:
			return readSignInInput(run, pipe, display)
		case <-run.Done():
			return run.Err()
		}
	})
}

func readSignInInput(ctx context.Context, pipe *winconsole.PhysicalDesktopPipe, display capture.Display) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for ctx.Err() == nil {
		action, err := signininput.Read(pipe)
		if err != nil {
			return err
		}

		if !slices.Contains(platform.Screens(), display) {
			return os.ErrPermission
		}

		if err := input.ApplyPhysicalSignIn(ctx, display, action); err != nil {
			return err
		}
	}

	return ctx.Err()
}
