//go:build windows && amd64 && cgo

package signinagent

import (
	"context"
	"os"
	"runtime"

	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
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
	return platform.WritePhysicalSignInFrames(ctx, pipe)
}
