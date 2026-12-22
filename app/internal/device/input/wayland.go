//go:build linux && !android && cgo

package input

func (d *wayland) key(k int32, state uint32) bool {
	if d.native != nil {
		client := d.native[d.focus]
		return client != nil && client.Key(k, state)
	}
	return d.session.Notify("KeyboardKeysym", k, state)
}

func (d *wayland) button(b int32, state uint32) bool {
	if d.native != nil {
		client := d.native[d.pointer]
		return client != nil && client.Button(b, state)
	}
	return d.session.Notify("PointerButton", b, state)
}
func (d *wayland) foreground() uint32 { return d.focus }
func (d *wayland) apply(e Event) bool {
	var state uint32
	if e.Down {
		state = 1
	}
	switch e.Kind {
	case "focus":
		d.focus = 0
		if d.native != nil {
			if name, ok := d.session.Output(e.Monitor); ok && focusOutput(name) {
				d.focus = e.Monitor
			}
		}
		return true
	case "move":
		d.pointer = e.Monitor
		if d.native != nil {
			size := d.bounds[e.Monitor]
			client := d.native[e.Monitor]
			return client != nil && client.Move(e.X, e.Y, size.X, size.Y)
		}
		return d.session.Notify("PointerMotionAbsolute", e.Monitor, float64(e.X), float64(e.Y))
	case "wheel":
		if d.pointer != e.Monitor {
			return true
		}
		if e.Y != 120 && e.Y != -120 {
			return false
		}
		if d.native != nil {
			client := d.native[e.Monitor]
			return client != nil && client.Wheel(-e.Y/120)
		}
		return d.session.Notify("PointerAxisDiscrete", uint32(0), int32(-e.Y/120))
	case buttonEvent:
		b := int32(0x110)
		if e.Code == "right" {
			b++
		} else if e.Code != "left" {
			return false
		}
		if !e.Down && !d.buttons[b] {
			return true
		}
		d.buttons[b] = e.Down
		if !d.button(b, state) {
			return false
		}
		if e.Down {
			d.focus = e.Monitor
		}
		return true
	case keyEvent:
		k := int32(symbol(e.Code))
		if k == 0 || !e.Down && !d.keys[k] {
			return true
		}
		d.keys[k] = e.Down
		return d.key(k, state)
	}
	return false
}

func (d *wayland) release() {
	for k, down := range d.keys {
		if down && !d.key(k, 0) {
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
