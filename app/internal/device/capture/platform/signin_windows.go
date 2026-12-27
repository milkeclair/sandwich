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
func WritePhysicalSignInFrames(ctx context.Context, local interface {
	io.WriteCloser
	SetWriteDeadline(time.Time) error
}, delivered func(capture.Display)) error {
	defer local.Close()
	stop := context.AfterFunc(ctx, func() { _ = local.Close() })
	defer stop()

	err := StreamPhysicalSignIn(ctx, func(display capture.Display, frame *image.RGBA) error {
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
	if ctx.Err() != nil {
		return ctx.Err()
	}

	return err
}

// StreamPhysicalSignIn はサインイン待ちの物理コンソールだけを取得する。
// フレームはエンコード前の BGRA。受け取り側は呼び出しが終わるまでに処理する。
func StreamPhysicalSignIn(ctx context.Context, receive func(capture.Display, *image.RGBA) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	active := winconsole.OnPhysicalSignInDesktop
	if err := checkPhysicalSignIn(ctx, active); err != nil {
		return err
	}

	screens := Screens()

	if err := checkPhysicalSignIn(ctx, active); err != nil {
		return err
	}

	if len(screens) == 0 {
		return os.ErrNotExist
	}

	desktops := make([]Desktop, len(screens))
	defer func() {
		for i := range desktops {
			desktop := &desktops[i]
			if desktop.pixels != nil {
				clear(desktop.pixels.Pix)
			}

			desktop.Close()
		}
	}()

	const interval = time.Second / capture.PhysicalSignInFPS
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		for i, screen := range screens {
			desktop := &desktops[i]

			frame, err := physicalSignInFrame(ctx, active, func() *image.RGBA {
				previous := desktop.pixels

				frame := desktop.BGRA(screen, screen.Bounds.Size())
				if previous != nil && previous != desktop.pixels {
					clear(previous.Pix)
				}

				return frame
			})
			if err != nil {
				return err
			}

			if err := receive(screen, frame); err != nil {
				return err
			}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
