//go:build windows && amd64

package capture

import (
	"encoding/binary"
	"image"
	"io"
	"math"
	"os"
)

// WriteLocalStop sends a stop record on the authenticated local capture pipe.
func WriteLocalStop(dst io.Writer) error {
	var header [localFrameHeader]byte
	binary.LittleEndian.PutUint32(header[:], localStopVersion)

	return writeFrameBytes(dst, header[:])
}

func encodeFramePoint(point image.Point) (localFramePoint, bool) {
	if point.X < math.MinInt32 || point.X > math.MaxInt32 || point.Y < math.MinInt32 || point.Y > math.MaxInt32 {
		return localFramePoint{}, false
	}

	return localFramePoint{X: int32(point.X), Y: int32(point.Y)}, true
}

// LocalFrame は照合済みのローカル通信路へ送る画面の位置と BGRA。
type LocalFrame struct {
	Display Display
	Pixels  *image.RGBA
}

func WriteLocalFrame(dst io.Writer, local LocalFrame) error {
	display, frame := local.Display, local.Pixels
	minimum, minOK := encodeFramePoint(display.Bounds.Min)

	maximum, maxOK := encodeFramePoint(display.Bounds.Max)
	if !minOK || !maxOK {
		return os.ErrInvalid
	}

	fields := localFrameFields{Version: localFrameVersion, ID: display.ID, Min: minimum, Max: maximum}

	stride, length := fields.size()
	if length == 0 || frame == nil || frame.Rect.Size() != display.Bounds.Size() || frame.Stride != stride || len(frame.Pix) != length {
		return os.ErrInvalid
	}

	var header [localFrameHeader]byte
	if _, err := binary.Encode(header[:], binary.LittleEndian, fields); err != nil {
		return err
	}

	if err := writeFrameBytes(dst, header[:]); err != nil {
		return err
	}

	return writeFrameBytes(dst, frame.Pix)
}

func writeFrameBytes(dst io.Writer, frame []byte) error {
	size, err := dst.Write(frame)
	if err == nil && size != len(frame) {
		return io.ErrShortWrite
	}

	return err
}
