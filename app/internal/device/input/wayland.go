//go:build linux && !android && cgo

package input

import (
	"image"
	"math"
)

const (
	leftButton int32 = 0x110
)

func (d *wayland) key(keysym int32, press uint32) bool {
	if d.native != nil {
		client := d.native[d.focus]

		return client != nil && client.Key(keysym, press)
	}

	return d.session.Notify("KeyboardKeysym", keysym, press)
}

func (d *wayland) button(b int32, press uint32) bool {
	if d.native != nil {
		client := d.native[d.pointer]

		return client != nil && client.Button(b, press)
	}

	return d.session.Notify("PointerButton", b, press)
}

func (d *wayland) foreground() uint32 { return d.focus }

func (d *wayland) apply(event Event) bool {
	if event.Relative {
		return d.relative(event)
	}

	switch event.Kind {
	case "focus":
		return d.selectFocus(event.Monitor)
	case "move":
		d.pointer = event.Monitor
		if d.native != nil {
			size := d.bounds[event.Monitor]
			client := d.native[event.Monitor]

			return client != nil && client.Move(image.Pt(event.X, event.Y), size)
		}

		return d.session.Notify("PointerMotionAbsolute", event.Monitor, float64(event.X), float64(event.Y))
	case "wheel":
		return d.wheel(event)
	case buttonEvent:
		return d.click(event)
	case keyEvent:
		return d.stroke(event.Code, event.Down)
	}

	return false
}

func pressed(down bool) uint32 {
	if down {
		return 1
	}

	return 0
}

func (d *wayland) wheel(event Event) bool {
	if d.pointer != event.Monitor {
		return true
	}

	if !event.validWheel() {
		return false
	}

	if event.Code == wheelPixels {
		// 既存の離散入力と同じく、一目盛りを10単位に換算する。
		const units = 10

		amount := -float64(event.Y) * units / wheelStep
		if d.native == nil {
			return d.session.Notify("PointerAxis", float64(0), amount)
		}

		client := d.native[event.Monitor]

		return client != nil && client.Scroll(amount)
	}

	direction := int32(1)
	if event.Y > 0 {
		direction = -1
	}

	if d.native != nil {
		client := d.native[event.Monitor]

		return client != nil && client.Wheel(direction)
	}

	return d.session.Notify("PointerAxisDiscrete", uint32(0), direction)
}

func (d *wayland) click(event Event) bool {
	b := leftButton
	if event.Code == "right" {
		b++
	} else if event.Code != "left" {
		return false
	}

	if !event.Down && !d.buttons[b] {
		return true
	}

	d.buttons[b] = event.Down
	if !d.button(b, pressed(event.Down)) {
		return false
	}

	if event.Down {
		d.focus = event.Monitor
	}

	return true
}

func (d *wayland) stroke(code string, down bool) bool {
	if value, ok := punctuation(code); ok {
		if !down {
			return true
		}

		if d.native == nil {
			return d.key(value, 1) && d.key(value, 0)
		}

		return d.typeSymbol(value)
	}

	sym := symbol(code)
	if sym > math.MaxInt32 {
		return false
	}

	keysym := int32(sym)
	if keysym == 0 || !down && !d.keys[keysym] {
		return true
	}

	d.keys[keysym] = down

	return d.key(keysym, pressed(down))
}

func (d *wayland) release() {
	for keysym, down := range d.keys {
		if down && !d.key(keysym, 0) {
			break
		}
	}

	for b, down := range d.buttons {
		if down && !d.button(b, 0) {
			break
		}
	}

	d.focus = 0
	d.pointer = 0
	clear(d.keys)
	clear(d.buttons)
}

func (d *wayland) selectFocus(monitor uint32) bool {
	d.focus = 0
	if d.native != nil {
		if name, ok := d.session.Output(monitor); ok && focusOutput(name) {
			d.focus = monitor
		}
	}

	return true
}
