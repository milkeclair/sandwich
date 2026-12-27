//go:build cgo && (windows || linux || (darwin && !ios))

package recovery

import (
	"context"
	"image"
	"io"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/media/vp9"
)

// EncodePhysicalSignInVideo は照合済みのローカル通信路から読み込み、操作側が選んだ画面を VP9 に変換する。
func EncodePhysicalSignInVideo(ctx context.Context, local io.ReadCloser, screen capture.Display, send func([]byte) error) error {
	defer local.Close()
	stop := context.AfterFunc(ctx, func() { _ = local.Close() })
	defer stop()

	var encoder vp9.Encoder
	defer encoder.Close()
	var frame image.RGBA
	defer func() { clear(frame.Pix[:cap(frame.Pix)]) }()
	const kbps = 4000

	for ctx.Err() == nil {
		display, err := capture.ReadLocalFrame(local, &frame)

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err != nil {
			return err
		}

		if screen == (capture.Display{}) {
			screen = display
		}

		if display != screen {
			continue
		}

		encoded := encoder.Compress(&frame, vp9.Options{FPS: capture.PhysicalSignInFPS, Kbps: kbps, BGRA: true})
		if len(encoded) == 0 {
			return os.ErrInvalid
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		if err := send(encoded); err != nil {
			return err
		}
	}

	return ctx.Err()
}
