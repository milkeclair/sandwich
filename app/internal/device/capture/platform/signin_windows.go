//go:build windows && amd64 && cgo

package platform

import (
	"context"
	"image"
	"io"
	"os"
	"runtime"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

// WritePhysicalSignInFrames は認証済みのローカル通信路に限り、画面の生データを渡す。
func WritePhysicalSignInFrames(
	ctx context.Context,
	local interface {
		io.Writer
		SetWriteDeadline(time.Time) error
	},
	delivered func(capture.Display),
) error {
	return StreamPhysicalSignIn(ctx, func(display capture.Display, frame *image.RGBA) error {
		if err := local.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
			return err
		}

		if err := capture.WriteLocalFrame(local, display, frame); err != nil {
			return err
		}

		if delivered != nil {
			delivered(display)
		}

		return nil
	})
}

// StreamPhysicalSignIn はサインイン待ちの物理コンソールだけを取得する。
// フレームはエンコード前の BGRA。受け取り側は呼び出しが終わるまでに処理する。
func StreamPhysicalSignIn(ctx context.Context, receive func(capture.Display, *image.RGBA) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := checkPhysicalSignIn(ctx, winconsole.OnPhysicalSignInDesktop, winconsole.PhysicalStopRequested); err != nil {
		return err
	}

	screens := Screens()

	if err := checkPhysicalSignIn(ctx, winconsole.OnPhysicalSignInDesktop, winconsole.PhysicalStopRequested); err != nil {
		return err
	}

	if len(screens) == 0 {
		return os.ErrNotExist
	}

	desktops := make([]Desktop, len(screens))
	defer closeSecureDesktopScreens(desktops)

	const interval = time.Second / capture.PhysicalSignInFPS
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := captureSignInDisplays(ctx, screens, desktops, receive); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func captureSignInDisplays(ctx context.Context, screens capture.Layout, desktops []Desktop, receive func(capture.Display, *image.RGBA) error) error {
	for index, screen := range screens {
		frame, err := physicalSignInFrame(ctx, winconsole.OnPhysicalSignInDesktop, winconsole.PhysicalStopRequested, func() *image.RGBA {
			return captureSecureDesktop(&desktops[index], screen)
		})
		if err != nil {
			return err
		}

		if err := receive(screen, frame); err != nil {
			return err
		}
	}

	return nil
}
