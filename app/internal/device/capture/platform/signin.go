package platform

import (
	"context"
	"image"
	"os"
)

func checkPhysicalSignIn(ctx context.Context, active func() bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !active() {
		return os.ErrPermission
	}

	return nil
}

func physicalSignInFrame(ctx context.Context, active func() bool, read func() *image.RGBA) (*image.RGBA, error) {
	if err := checkPhysicalSignIn(ctx, active); err != nil {
		return nil, err
	}

	frame := read()
	if err := checkPhysicalSignIn(ctx, active); err != nil {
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
