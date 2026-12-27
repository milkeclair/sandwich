//go:build freerdp && cgo

package viewer

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/media/codec"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

// Picture は操作画面に一緒に渡す画像と入力先の世代を保持する。
type Picture struct {
	Image      []byte `json:"image"`
	Generation uint64 `json:"generation"`
	Codec      string `json:"codec,omitempty"`
}

// Next は描画側から要求された画像だけを変換する。通信処理は描画を待たない。
func (desk *Desktop) Next(ctx context.Context) (Picture, error) {
	select {
	case <-ctx.Done():
		return Picture{}, ctx.Err()
	case frame := <-desk.frames:
		if err := ctx.Err(); err != nil {
			return Picture{}, err
		}

		if frame == nil || frame.Generation == 0 {
			return Picture{}, rdp.ErrStream
		}

		encoded := codec.Encode(frame.RGBA)

		if err := ctx.Err(); err != nil {
			return Picture{}, err
		}

		if len(encoded) == 0 {
			return Picture{}, rdp.ErrStream
		}

		return Picture{Image: encoded, Generation: frame.Generation}, nil
	}
}
