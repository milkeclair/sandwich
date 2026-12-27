package host

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

type snapshotter interface {
	Preview(context.Context, capture.Display) *image.RGBA
}

func (v *video) thumbnail(ctx context.Context, display capture.Display) []byte {
	if ctx.Err() != nil {
		return nil
	}

	var frame *image.RGBA
	if portal, ok := v.source.(snapshotter); ok {
		frame = portal.Preview(ctx, display)
	} else {
		frame = platform.NewReader()(display)
	}

	if frame == nil || ctx.Err() != nil {
		return nil
	}

	return compressPreview(ctx, frame)
}

// Base64とヘッダーを含めて、Linuxの受信上限16KiBに収める。
const previewBytes = 11 * 1024

func compressPreview(ctx context.Context, frame *image.RGBA) []byte {
	const quality = 68

	for _, edge := range [...]int{640, 384, 192} {
		if ctx.Err() != nil {
			return nil
		}

		var encoded bytes.Buffer
		if jpeg.Encode(&encoded, shrink(frame, edge), &jpeg.Options{Quality: quality}) != nil {
			return nil
		}

		if encoded.Len() <= previewBytes {
			return encoded.Bytes()
		}
	}

	return nil
}

func shrink(src *image.RGBA, edge int) *image.RGBA {
	width, height := src.Rect.Dx(), src.Rect.Dy()
	longest := max(width, height)

	if longest <= edge {
		return src
	}

	w, h := max(1, width*edge/longest), max(1, height*edge/longest)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := range h {
		for x := range w {
			dst.SetRGBA(x, y, src.RGBAAt(src.Rect.Min.X+x*width/w, src.Rect.Min.Y+y*height/h))
		}
	}

	return dst
}
