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
	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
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

	if !winconsole.OnLoginDesktop() {
		return os.ErrPermission
	}

	launch, err := winconsole.ParseLoginLaunch(args)
	if err != nil {
		return err
	}

	return withCaptureService(launch, func(service windows.Handle) error {
		pipe, err := winconsole.DialLoginPipe(launch.Path, service)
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
	image, err := winconsole.OpenCaptureImage()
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
	publish := func(display capture.Display) {
		first.Do(func() { ready <- display })
	}

	return runDesktopWorker(ctx, pipe, desktopTasks{video: func(run context.Context) error {
		return platform.WriteLoginFrames(run, pipe, publish)
	}, input: func(run context.Context) error {
		select {
		case display := <-ready:
			return readLoginInput(run, pipe, display)
		case <-run.Done():
			return run.Err()
		}
	}})
}

func readLoginInput(ctx context.Context, pipe *winconsole.PhysicalDesktopPipe, display capture.Display) error {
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

		if err := input.ApplyConsoleLogin(ctx, display, action); err != nil {
			return err
		}
	}

	return ctx.Err()
}
