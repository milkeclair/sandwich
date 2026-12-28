//go:build windows && amd64 && cgo

package platform

import (
	"context"
	"image"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

type desktopGuard struct {
	active  func() bool
	stopped func() bool
}

func checkConsoleLogin(ctx context.Context, guard desktopGuard) error {
	active, stopped := guard.active, guard.stopped

	if err := ctx.Err(); err != nil {
		return err
	}

	if !active() {
		return os.ErrPermission
	}

	if stopped != nil && stopped() {
		return capture.ErrLocalStop
	}

	return nil
}

func consoleLoginFrame(ctx context.Context, guard desktopGuard, read func() *image.RGBA) (*image.RGBA, error) {
	if err := checkConsoleLogin(ctx, guard); err != nil {
		return nil, err
	}

	frame := read()
	if err := checkConsoleLogin(ctx, guard); err != nil {
		if frame != nil {
			clear(frame.Pix)
		}

		return nil, err
	}

	if frame == nil {
		return nil, os.ErrNotExist
	}

	return frame, nil
}
