//go:build linux && !android && cgo

package input

import "image"

func (d *wayland) relative(event Event) bool {
	if event.Kind == buttonEvent && !event.Down {
		return d.click(event)
	}

	if !d.relativeTarget(event.Monitor) {
		return true
	}

	d.pointer = event.Monitor
	switch event.Kind {
	case buttonEvent:
		return d.click(event)
	case wheelEvent:
		return d.wheel(event)
	case moveEvent:
		if d.native == nil {
			return d.session.Notify("PointerMotion", float64(event.X), float64(event.Y))
		}

		client := d.native[event.Monitor]

		return client != nil && client.Delta(image.Pt(event.X, event.Y))
	}

	return false
}

// 固定開始時の reset で pointer と focus が空になるため、初動は共有中の出力と照合する。
func (d *wayland) relativeTarget(monitor uint32) bool {
	if monitor == 0 {
		return false
	}

	if d.pointer != 0 || d.focus != 0 {
		return d.pointer == monitor || d.focus == monitor
	}

	if d.native != nil {
		return d.native[monitor] != nil
	}

	layout := d.session.Screens()

	return len(layout) == 1 && layout[0].ID == monitor
}
