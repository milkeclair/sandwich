package vnc

import (
	"encoding/binary"
	"image"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

type controls struct {
	keys    map[string]uint32
	point   image.Point
	buttons byte
}

// Input はNextの受信待ち中にも呼び出せる。送信エラー時は接続を閉じる。
func (display *Display) Input(generation uint64, event input.Event) error {
	display.mu.Lock()
	defer display.mu.Unlock()

	if display.last == nil || generation != display.generation {
		return nil
	}

	pressed := &display.controls

	switch event.Kind {
	case "reset":
		return display.release()
	case "key":
		return display.key(event.Code, event.Down)
	case "move", "button":
		layout := capture.Layout{{Bounds: display.size}}

		point, ok := layout.Point(0, event.X, event.Y)
		if !ok {
			return nil
		}

		if event.Kind == "button" {
			var mask byte

			switch event.Code {
			case "left":
				mask = 1
			case "right":
				mask = 4
			default:
				return nil
			}

			if event.Down {
				pressed.buttons |= mask
			} else if pressed.buttons&mask != 0 {
				pressed.buttons &^= mask
			} else {
				return nil
			}
		}

		pressed.point = point

		return display.pointer(pressed.buttons)
	case "wheel":
		return display.scroll(event.Y)
	}

	return nil
}

func (display *Display) scroll(delta int) error {
	pressed := &display.controls
	const step = 120
	var wheel byte

	switch delta {
	case step:
		wheel = 8
	case -step:
		wheel = 16
	default:
		return nil
	}

	if err := display.pointer(pressed.buttons | wheel); err != nil {
		return err
	}

	return display.pointer(pressed.buttons)
}

func (display *Display) pointer(mask byte) error {
	point := display.controls.point
	packet := [6]byte{5, mask}
	binary.BigEndian.PutUint16(packet[2:], uint16(point.X))
	binary.BigEndian.PutUint16(packet[4:], uint16(point.Y))

	return write(display.stream, packet[:])
}

func (display *Display) key(code string, down bool) error {
	pressed := &display.controls
	// Shiftを先に離しても、押下時と同じkeysymで解放する。
	symbol := pressed.keys[code]
	if symbol == 0 {
		if !down {
			return nil
		}

		symbol = keysym(code, pressed.keys["ShiftLeft"] != 0 || pressed.keys["ShiftRight"] != 0)
		if symbol == 0 {
			return nil
		}
	}

	packet := [8]byte{4}
	if down {
		packet[1] = 1
	}

	binary.BigEndian.PutUint32(packet[4:], symbol)

	if err := write(display.stream, packet[:]); err != nil {
		return err
	}

	if down {
		if pressed.keys == nil {
			pressed.keys = make(map[string]uint32)
		}

		pressed.keys[code] = symbol
	} else {
		delete(pressed.keys, code)
	}

	return nil
}

func (display *Display) release() error {
	pressed := &display.controls
	for code := range pressed.keys {
		if err := display.key(code, false); err != nil {
			return err
		}
	}

	if pressed.buttons != 0 {
		if err := display.pointer(0); err != nil {
			return err
		}
	}

	*pressed = controls{}

	return nil
}
