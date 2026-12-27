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
	if !winconsole.OnPhysicalSignInDesktop() {
		return os.ErrPermission
	}
	launch, err := winconsole.ParsePhysicalSignInLaunch(args)
	if err != nil {
		return err
	}
	image, err := winconsole.OpenPhysicalSignInCaptureImage()
	if err != nil {
		return err
	}
	defer image.Close()
	if !image.MatchesProcess(windows.CurrentProcess()) {
		return os.ErrPermission
	}

	service, err := winconsole.OpenLauncher(launch)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(service)
	pipe, err := winconsole.DialPhysicalSignInPipe(launch.Path, service)
	if err != nil {
		return err
	}
	return captureAndInput(ctx, pipe)
}

func captureAndInput(ctx context.Context, pipe *winconsole.PhysicalSignInPipe) error {
	parent := ctx
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ready := make(chan capture.Display, 1)
	inputDone := make(chan error, 1)
	go func() {
		defer cancel()
		select {
		case display := <-ready:
			inputDone <- readSignInInput(ctx, pipe, display)
		case <-ctx.Done():
			inputDone <- ctx.Err()
		}
	}()

	var first sync.Once
	videoErr := platform.WritePhysicalSignInFrames(ctx, pipe, func(display capture.Display) {
		first.Do(func() { ready <- display })
	})
	cancel()
	inputErr := <-inputDone
	if parent.Err() != nil {
		return parent.Err()
	}
	if videoErr != nil && !errors.Is(videoErr, context.Canceled) {
		return videoErr
	}
	return inputErr
}

func readSignInInput(ctx context.Context, pipe *winconsole.PhysicalSignInPipe, display capture.Display) error {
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
