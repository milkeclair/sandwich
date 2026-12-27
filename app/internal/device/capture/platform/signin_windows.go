//go:build windows && amd64 && cgo

package platform

import (
	"context"
	"image"
	"os"
	"runtime"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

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

	const interval = 100 * time.Millisecond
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
