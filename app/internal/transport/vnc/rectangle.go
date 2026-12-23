package vnc

import (
	"encoding/binary"
	"image"
	"io"
)

func (display *Display) rectangles(count int) (*image.RGBA, error) {
	update := frameUpdate{remaining: display.size.Dx() * display.size.Dy()}
	var rect [12]byte

	for range count {
		if _, err := io.ReadFull(display.stream, rect[:]); err != nil {
			return nil, err
		}

		if err := display.updateRect(&update, rect); err != nil {
			return nil, err
		}
	}

	if update.frame != nil && display.last == nil && !opaque(update.frame) {
		return nil, ErrProtocol
	}

	return update.frame, nil
}

type frameUpdate struct {
	frame     *image.RGBA
	remaining int
	resized   bool
}

func (display *Display) updateRect(update *frameUpdate, rect [12]byte) error {
	// RFBのDesktopSizeは符号付き32ビットの-223。
	const desktopSize = 1<<32 - 223
	switch binary.BigEndian.Uint32(rect[8:]) {
	case desktopSize:
		// WayVNCは同じ更新の中で新しい寸法に続けて画素を送る。
		if update.resized {
			return ErrProtocol
		}

		if err := display.resize(rect[4:]); err != nil {
			return err
		}

		update.resized = true
		update.frame = nil
		update.remaining = display.size.Dx() * display.size.Dy()

		return nil
	case 0:
		return display.rawRect(update, rect)
	default:
		return ErrProtocol
	}
}

func (display *Display) rawRect(update *frameUpdate, rect [12]byte) error {
	left, top := pair(rect[:])

	width, height := pair(rect[4:])
	if width == 0 || height == 0 || left+width > display.size.Dx() || top+height > display.size.Dy() || width*height > update.remaining {
		return ErrProtocol
	}

	update.remaining -= width * height

	if update.frame == nil {
		update.frame = image.NewRGBA(display.size)
		if display.last != nil {
			copy(update.frame.Pix, display.last.Pix)
		}
	}

	return display.pixels(update.frame, image.Rect(left, top, left+width, top+height))
}

func opaque(frame *image.RGBA) bool {
	// 矩形が重なると面積の合計では全画素の受信を確認できない。
	for n := 3; n < len(frame.Pix); n += 4 {
		if frame.Pix[n] == 0 {
			return false
		}
	}

	return true
}

func (display *Display) pixels(frame *image.RGBA, area image.Rectangle) error {
	for row := area.Min.Y; row < area.Max.Y; row++ {
		at := frame.PixOffset(area.Min.X, row)

		line := frame.Pix[at : at+4*area.Dx()]
		if _, err := io.ReadFull(display.stream, line); err != nil {
			return err
		}

		for n := 3; n < len(line); n += 4 {
			line[n] = 255
		}
	}

	return nil
}
