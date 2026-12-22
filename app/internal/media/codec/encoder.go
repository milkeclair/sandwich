package codec

import "image"

const (
	pixelSize = 4
)

// Encode は不正な寸法の画像をネイティブ処理へ渡さずに拒否します。
func Encode(frame *image.RGBA) []byte {
	if frame == nil {
		return nil
	}

	w, h := frame.Rect.Dx(), frame.Rect.Dy()
	if w < 1 || h < 1 || w > 8192 || h > 8192 || frame.Stride < 4*w || frame.Stride > 1<<26 || int64(frame.Stride)*int64(h-1)+int64(w*pixelSize) > int64(len(frame.Pix)) {
		return nil
	}

	return encode(frame.Pix, w, h, frame.Stride)
}
