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

// WriteLoginFrames は認証済みのローカル通信路に限り、画面の生データを渡す。
func WriteLoginFrames(
	ctx context.Context,
	local interface {
		io.Writer
		SetWriteDeadline(time.Time) error
	},
	delivered func(capture.Display),
) error {
	return StreamConsoleLogin(ctx, func(display capture.Display, frame *image.RGBA) error {
		if err := local.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
			return err
		}

		if err := capture.WriteLocalFrame(local, capture.LocalFrame{Display: display, Pixels: frame}); err != nil {
			return err
		}

		if delivered != nil {
			delivered(display)
		}

		return nil
	})
}

// StreamConsoleLogin はサインイン待ちの物理コンソールだけを取得する。
// フレームはエンコード前の BGRA。受け取り側は呼び出しが終わるまでに処理する。
func StreamConsoleLogin(ctx context.Context, receive func(capture.Display, *image.RGBA) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := checkConsoleLogin(ctx, desktopGuard{active: winconsole.OnLoginDesktop, stopped: winconsole.PhysicalStopRequested}); err != nil {
		return err
	}

	screens := Screens()

	if err := checkConsoleLogin(ctx, desktopGuard{active: winconsole.OnLoginDesktop, stopped: winconsole.PhysicalStopRequested}); err != nil {
		return err
	}

	if len(screens) == 0 {
		return os.ErrNotExist
	}

	desktops := make([]Desktop, len(screens))
	defer closeDesktopScreens(desktops)

	const interval = time.Second / capture.ConsoleLoginFPS
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := captureLoginDisplays(ctx, loginScreens{screens: screens, desktops: desktops, receive: receive}); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

type loginScreens struct {
	screens  capture.Layout
	desktops []Desktop
	receive  func(capture.Display, *image.RGBA) error
}

func captureLoginDisplays(ctx context.Context, capture loginScreens) error {
	screens, desktops, receive := capture.screens, capture.desktops, capture.receive
	for index, screen := range screens {
		frame, err := consoleLoginFrame(ctx, desktopGuard{active: winconsole.OnLoginDesktop, stopped: winconsole.PhysicalStopRequested}, func() *image.RGBA {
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
