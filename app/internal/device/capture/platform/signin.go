package platform

import (
	"context"
	"image"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func checkPhysicalSignIn(ctx context.Context, active, stopped func() bool) error {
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

func physicalSignInFrame(ctx context.Context, active, stopped func() bool, read func() *image.RGBA) (*image.RGBA, error) {
	if err := checkPhysicalSignIn(ctx, active, stopped); err != nil {
		return nil, err
	}

	frame := read()
	if err := checkPhysicalSignIn(ctx, active, stopped); err != nil {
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
