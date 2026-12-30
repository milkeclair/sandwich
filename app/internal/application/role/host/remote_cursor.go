package host

import "image"

type pointerImage struct {
	position image.Point
	visible  bool
	icon     string
}

// Hyprland が通知する位置は出力内の論理座標で、映像は物理ピクセルの場合がある。
func (view selection) remoteCursor(cursor pointerImage) cursorUpdate {
	display := view.Layout[view.Index]

	point := cursor.position
	if desktop := display.Portal.Desktop; !desktop.Empty() {
		point.X = axis{from: desktop.Dx(), to: display.Bounds.Dx()}.scaled(point.X)
		point.Y = axis{from: desktop.Dy(), to: display.Bounds.Dy()}.scaled(point.Y)
	}

	current := cursorUpdate{sample: view.cursor(point, cursor.visible)}
	if current.sample.Cursor {
		current.icon = cursor.icon
	}

	return current
}

type axis struct{ from, to int }

func (a axis) scaled(value int) int {
	from, to := a.from, a.to
	if value < 0 || value >= from {
		return -1
	}

	return value * (to - 1) / max(1, from-1)
}
