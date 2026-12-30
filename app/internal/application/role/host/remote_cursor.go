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
		point.X = scaled(point.X, desktop.Dx(), display.Bounds.Dx())
		point.Y = scaled(point.Y, desktop.Dy(), display.Bounds.Dy())
	}

	current := cursorUpdate{sample: view.cursor(point, cursor.visible)}
	if current.sample.Cursor {
		current.icon = cursor.icon
	}

	return current
}

func scaled(value, from, to int) int {
	if value < 0 || value >= from {
		return -1
	}

	return value * (to - 1) / max(1, from-1)
}
