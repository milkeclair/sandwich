package capture

import (
	"encoding/binary"
	"errors"
	"image"
	"io"
	"os"
)

const (
	localFrameHeader  = 24
	localFrameVersion = 1
	localStopVersion  = 2
)

// ErrLocalStop は物理コンソールの利用者が共有を停止したことを示す。
var ErrLocalStop = errors.New("物理コンソールで共有を停止しました")

type localFramePoint struct {
	X, Y int32
}

type localFrameFields struct {
	Version, ID uint32
	Min, Max    localFramePoint
}

// ConsoleLoginFPS はサインイン画面の取得と圧縮で使うフレームレート。
const ConsoleLoginFPS = 10

// ReadLocalFrame は照合済みのローカル通信路から画面1枚を読み込み、バッファを再利用する。
func ReadLocalFrame(src io.Reader, frame *image.RGBA) (Display, error) {
	if frame == nil {
		return Display{}, os.ErrInvalid
	}

	fields, err := readFrameFields(src)
	if err != nil {
		return Display{}, err
	}

	display := Display{ID: fields.ID, Bounds: image.Rectangle{
		Min: image.Pt(int(fields.Min.X), int(fields.Min.Y)),
		Max: image.Pt(int(fields.Max.X), int(fields.Max.Y)),
	}}

	stride, length := fields.size()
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

func readFrameFields(src io.Reader) (localFrameFields, error) {
	var header [localFrameHeader]byte
	if _, err := io.ReadFull(src, header[:]); err != nil {
		return localFrameFields{}, err
	}

	var fields localFrameFields
	if _, err := binary.Decode(header[:], binary.LittleEndian, &fields); err != nil {
		return localFrameFields{}, err
	}

	if fields == (localFrameFields{Version: localStopVersion}) {
		return localFrameFields{}, ErrLocalStop
	}

	if fields.Version != localFrameVersion {
		return localFrameFields{}, os.ErrInvalid
	}

	return fields, nil
}

func (fields localFrameFields) size() (stride, length int) {
	const maxDimension = 8192

	width := int64(fields.Max.X) - int64(fields.Min.X)
	height := int64(fields.Max.Y) - int64(fields.Min.Y)

	if width <= 0 || height <= 0 || width > maxDimension || height > maxDimension {
		return 0, 0
	}

	const bytesPerPixel = 4

	return int(width * bytesPerPixel), int(width * height * bytesPerPixel)
}
