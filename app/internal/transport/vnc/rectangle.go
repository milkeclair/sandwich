package vnc

import (
	"encoding/binary"
	"image"
	"io"
)

func (display *Display) rectangles(count int) (*image.RGBA, error) {
	var frame *image.RGBA
	var rect [12]byte
	resized := false

	remaining := display.size.Dx() * display.size.Dy()
	for range count {
		if _, err := io.ReadFull(display.stream, rect[:]); err != nil {
			return nil, err
		}

		// RFBのDesktopSizeは符号付き32ビットの-223。
		const desktopSize = 1<<32 - 223
		switch binary.BigEndian.Uint32(rect[8:]) {
		case desktopSize:
			// WayVNCは同じ更新の中で新しい寸法に続けて画素を送る。
			if resized {
				return nil, ErrProtocol
			}

			if err := display.resize(rect[4:]); err != nil {
				return nil, err
			}

			resized = true
			frame = nil
			remaining = display.size.Dx() * display.size.Dy()
			continue
		case 0:
		default:
			return nil, ErrProtocol
		}

		left, top := pair(rect[:])

		width, height := pair(rect[4:])
		if width == 0 || height == 0 || left+width > display.size.Dx() || top+height > display.size.Dy() || width*height > remaining {
			return nil, ErrProtocol
		}

		remaining -= width * height

		if frame == nil {
			frame = image.NewRGBA(display.size)
			if display.last != nil {
				copy(frame.Pix, display.last.Pix)
			}
		}

		if err := display.pixels(frame, left, top, width, height); err != nil {
			return nil, err
		}
	}

	if frame != nil && display.last == nil {
		// 矩形が重なると面積の合計では全画素の受信を確認できない。
		for n := 3; n < len(frame.Pix); n += 4 {
			if frame.Pix[n] == 0 {
				return nil, ErrProtocol
			}
		}
	}

	return frame, nil
}

func (display *Display) pixels(frame *image.RGBA, left, top, width, height int) error {
	for row := top; row < top+height; row++ {
		at := frame.PixOffset(left, row)

		line := frame.Pix[at : at+4*width]
		if _, err := io.ReadFull(display.stream, line); err != nil {
			return err
		}

		for n := 3; n < len(line); n += 4 {
			line[n] = 255
		}
	}

	return nil
}
