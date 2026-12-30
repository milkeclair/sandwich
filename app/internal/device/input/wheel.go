//go:build (darwin && !ios && cgo) || (windows && amd64) || (linux && !android && cgo)

package input

const wheelStep = 120

// 旧版は常に1目盛りを送る。細かい移動を許すのは距離を明示した場合だけ。
func (event Event) validWheel() bool {
	if event.Code == wheelPixels {
		return event.Y != 0 && event.Y >= -wheelStep && event.Y <= wheelStep
	}

	return event.Y == wheelStep || event.Y == -wheelStep
}
