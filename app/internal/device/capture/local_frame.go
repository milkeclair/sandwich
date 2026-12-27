package capture

import (
	"encoding/binary"
	"image"
	"io"
	"math"
	"os"
)

const localFrameHeader = 24
const localFrameVersion = 1

// PhysicalSignInFPS はサインイン画面の取得と圧縮で使うフレームレート。
const PhysicalSignInFPS = 10

// WriteLocalFrame は照合済みのローカル通信路に、画面の位置と BGRA を送る。
func WriteLocalFrame(dst io.Writer, display Display, frame *image.RGBA) error {
	stride, length := localFrameSize(display.Bounds)
	if length == 0 || frame == nil || frame.Rect.Size() != display.Bounds.Size() || frame.Stride != stride || len(frame.Pix) != length {
		return os.ErrInvalid
	}

	var header [localFrameHeader]byte

	fields := [...]uint32{localFrameVersion, display.ID, uint32(display.Bounds.Min.X), uint32(display.Bounds.Min.Y), uint32(display.Bounds.Max.X), uint32(display.Bounds.Max.Y)}
	for i, value := range fields {
		binary.LittleEndian.PutUint32(header[i*4:], value)
	}

	if err := writeFrameBytes(dst, header[:]); err != nil {
		return err
	}

	return writeFrameBytes(dst, frame.Pix)
}

// ReadLocalFrame は照合済みのローカル通信路から画面1枚を読み込み、バッファを再利用する。
func ReadLocalFrame(src io.Reader, frame *image.RGBA) (Display, error) {
	var header [localFrameHeader]byte
	if _, err := io.ReadFull(src, header[:]); err != nil {
		return Display{}, err
	}

	if binary.LittleEndian.Uint32(header[:4]) != localFrameVersion {
		return Display{}, os.ErrInvalid
	}

	coordinate := func(index int) int { return int(int32(binary.LittleEndian.Uint32(header[index:]))) }
	display := Display{ID: binary.LittleEndian.Uint32(header[4:8]), Bounds: image.Rectangle{
		Min: image.Pt(coordinate(8), coordinate(12)), Max: image.Pt(coordinate(16), coordinate(20)),
	}}

	stride, length := localFrameSize(display.Bounds)
	if length == 0 {
		return Display{}, os.ErrInvalid
	}

	if cap(frame.Pix) < length {
		clear(frame.Pix[:cap(frame.Pix)])
		frame.Pix = make([]byte, length)
	} else {
		frame.Pix = frame.Pix[:length]
	}

	if _, err := io.ReadFull(src, frame.Pix); err != nil {
		clear(frame.Pix)

		return Display{}, err
	}

	frame.Rect, frame.Stride = image.Rectangle{Max: display.Bounds.Size()}, stride

	return display, nil
}

func localFrameSize(bounds image.Rectangle) (stride, length int) {
	const maxDimension = 8192

	if bounds.Min.X < math.MinInt32 || bounds.Min.Y < math.MinInt32 || bounds.Max.X > math.MaxInt32 || bounds.Max.Y > math.MaxInt32 {
		return 0, 0
	}

	width := int64(bounds.Max.X) - int64(bounds.Min.X)

	height := int64(bounds.Max.Y) - int64(bounds.Min.Y)
	if width <= 0 || height <= 0 || width > maxDimension || height > maxDimension {
		return 0, 0
	}

	return int(width * 4), int(width * height * 4)
}

func writeFrameBytes(dst io.Writer, data []byte) error {
	size, err := dst.Write(data)
	if err == nil && size != len(data) {
		return io.ErrShortWrite
	}

	return err
}
