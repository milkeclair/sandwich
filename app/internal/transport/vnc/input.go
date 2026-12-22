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

	state := &display.controls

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
				state.buttons |= mask
			} else if state.buttons&mask != 0 {
				state.buttons &^= mask
			} else {
				return nil
			}
		}

		state.point = point

		return display.pointer(state.buttons)
	case "wheel":
		return display.scroll(event.Y)
	}

	return nil
}

func (display *Display) scroll(delta int) error {
	state := &display.controls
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

	if err := display.pointer(state.buttons | wheel); err != nil {
		return err
	}

	return display.pointer(state.buttons)
}

func (display *Display) pointer(mask byte) error {
	point := display.controls.point
	data := [6]byte{5, mask}
	binary.BigEndian.PutUint16(data[2:], uint16(point.X))
	binary.BigEndian.PutUint16(data[4:], uint16(point.Y))

	return write(display.stream, data[:])
}

func (display *Display) key(code string, down bool) error {
	state := &display.controls
	// Shiftを先に離しても、押下時と同じkeysymで解放する。
	symbol := state.keys[code]
	if symbol == 0 {
		if !down {
			return nil
		}

		symbol = keysym(code, state.keys["ShiftLeft"] != 0 || state.keys["ShiftRight"] != 0)
		if symbol == 0 {
			return nil
		}
	}

	data := [8]byte{4}
	if down {
		data[1] = 1
	}

	binary.BigEndian.PutUint32(data[4:], symbol)

	if err := write(display.stream, data[:]); err != nil {
		return err
	}

	if down {
		if state.keys == nil {
			state.keys = make(map[string]uint32)
		}

		state.keys[code] = symbol
	} else {
		delete(state.keys, code)
	}

	return nil
}

func (display *Display) release() error {
	state := &display.controls
	for code := range state.keys {
		if err := display.key(code, false); err != nil {
			return err
		}
	}

	if state.buttons != 0 {
		if err := display.pointer(0); err != nil {
			return err
		}
	}

	*state = controls{}

	return nil
}
