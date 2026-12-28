//go:build windows && amd64 && cgo

package recovery

import (
	"context"
	"image"
	"io"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/media/vp9"
)

type LoginVideo struct {
	Local  io.ReadCloser
	Screen capture.Display
	Send   func([]byte) error
}

// EncodeConsoleVideo は照合済みのローカル通信路から読み込み、操作側が選んだ画面を VP9 に変換する。
func EncodeConsoleVideo(ctx context.Context, input LoginVideo) error {
	local, screen, send := input.Local, input.Screen, input.Send
	defer func() { _ = local.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = local.Close() })
	defer stop()

	video := signInEncoder{screen: screen}
	defer video.close()

	for ctx.Err() == nil {
		encoded, err := video.read(ctx, local)
		if err != nil {
			return err
		}

		if encoded != nil {
			if err := send(encoded); err != nil {
				return err
			}
		}
	}

	return ctx.Err()
}

type signInEncoder struct {
	encoder vp9.Encoder
	frame   image.RGBA
	screen  capture.Display
}

func (video *signInEncoder) close() {
	video.encoder.Close()
	clear(video.frame.Pix[:cap(video.frame.Pix)])
}

func (video *signInEncoder) read(ctx context.Context, local io.Reader) ([]byte, error) {
	display, failure := capture.ReadLocalFrame(local, &video.frame)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if failure != nil {
		return nil, failure
	}

	if video.screen == (capture.Display{}) {
		video.screen = display
	}

	if display != video.screen {
		return nil, nil
	}

	const kbps = 4000

	encoded := video.encoder.Compress(&video.frame, vp9.Options{FPS: capture.ConsoleLoginFPS, Kbps: kbps, BGRA: true})
	if len(encoded) == 0 {
		return nil, os.ErrInvalid
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return encoded, nil
}
