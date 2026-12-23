package codec

import "image"

type layout struct {
	width, height, stride int32
}

// Encode は不正な寸法の画像をネイティブ処理へ渡さずに拒否します。
func Encode(frame *image.RGBA) []byte {
	if frame == nil || frame.Rect.Empty() {
		return nil
	}

	width, height, stride := frame.Rect.Dx(), frame.Rect.Dy(), frame.Stride
	if width < 1 || width > 8192 || height < 1 || height > 8192 || stride < 1 || stride > 1<<26 {
		return nil
	}

	const pixelSize = 4

	row := width * pixelSize
	if stride < row || int64(stride)*int64(height-1)+int64(row) > int64(len(frame.Pix)) {
		return nil
	}

	return encode(frame, layout{int32(width), int32(height), int32(stride)})
}
