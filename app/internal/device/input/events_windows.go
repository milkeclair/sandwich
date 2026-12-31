//go:build windows && amd64

package input

import (
	"image"
	"math"
)

// 通常のデスクトップでも、権限の異なるウィンドウへの入力は拒否される。
// 拒否された操作を別の画面で再送せず、共有停止の条件だけを確認する。
func (k *keyboard) apply(event Event) bool {
	if event.Relative && !k.acceptRelative(event) {
		k.moves.add(event.Kind, "moveFocusDrop")

		return true
	}

	switch event.Kind {
	case focusEvent:
		_, _, _ = enumWindows.Call(focusWindow, uintptr(event.Monitor))

		return true
	case keyEvent:
		if open, ok := imeRequest(event.Code); ok {
			return !event.Down || setIME(event.Monitor, open) || k.safe()
		}

		return k.stroke(event.Code, event.Down) || k.safe()
	case buttonEvent:
		return k.applyButton(event)
	case moveEvent:
		return k.applyMove(event) || k.safe()
	case wheelEvent:
		if !event.validWheel() {
			return false
		}

		// Win32 は負方向も含む符号付きの移動量を DWORD で受け取る。
		return mouse(mouseWheel, uint32(event.Y&math.MaxUint32)) || k.safe()
	}

	return false
}

func (k *keyboard) applyButton(event Event) bool {
	if event.Down && !event.Relative && !absoluteClickReady(event) {
		return k.safe()
	}

	return k.click(event.Code, event.Down) || k.safe()
}

func (k *keyboard) applyFocusPointer(event Event) bool {
	return k.apply(event)
}

func (k *keyboard) release() {
	for code, down := range k.keys {
		if down {
			key(code, released)
		}
	}

	for flag, down := range k.buttons {
		if down {
			mouse(flag*upFactor, 0)
		}
	}

	clear(k.keys)
	clear(k.buttons)
}

func (*keyboard) foreground() uint32 {
	window, _, _ := foregroundWindow.Call()
	if window == 0 {
		return 0
	}

	monitor, _, _ := monitorFromWindow.Call(window, 0)

	return monitorID(monitor)
}

func (k *keyboard) click(code string, down bool) bool {
	flag := leftDown
	if code == rightButton {
		flag = rightDown
	} else if code != "left" {
		return false
	}

	if !down && !k.buttons[flag] {
		return true
	}

	action := flag
	if !down {
		action *= upFactor
	}

	if !mouse(action, 0) {
		return false
	}

	k.buttons[flag] = down

	return true
}

func (k *keyboard) stroke(name string, down bool) bool {
	if value, ok := punctuation(name); ok {
		return !down || typeSymbol(value)
	}

	code := lookup(name)
	if code == 0 || (!down && !k.keys[code]) {
		return true
	}

	if !key(code, down) {
		return false
	}

	k.keys[code] = down

	return true
}

func (k *keyboard) observeMoves(counts motionCounts) { k.moves = counts }

func (k *keyboard) applyMove(event Event) bool {
	success := moveMouse(image.Pt(event.X, event.Y), event.Relative)
	if k.moves == nil {
		return success
	}

	if !success {
		k.moves.add(event.Kind, "moveFailed")

		return false
	}

	k.moves.add(event.Kind, "moveSucceeded")

	if !event.Relative {
		// API の成功と実際の移動は一致しないことがある。再送はしない。
		point, ok := currentPointer()
		k.moves.recordPosition(event, observation{point: point, valid: ok})
	}

	return true
}

type observation struct {
	point physicalPoint
	valid bool
}

func (counts motionCounts) recordPosition(event Event, observed observation) {
	point, ok := observed.point, observed.valid
	switch {
	case !ok:
		counts.add(event.Kind, "moveUnreadable")
	case int(point.X) == event.X && int(point.Y) == event.Y:
		counts.add(event.Kind, "moveMatched")
	default:
		counts.add(event.Kind, "moveMismatch")
	}
}
