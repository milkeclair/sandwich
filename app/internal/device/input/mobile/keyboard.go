// Package mobile は Android の入力欄に渡すキーと修飾状態を扱います。
package mobile

// Keyboard はリモートの修飾キーを端末の物理キーと分けて保持します。
type Keyboard struct {
	leftShift, rightShift, leftCtrl, rightCtrl bool
}

// Stroke は押下と解放を同じ入力欄で処理するための一打です。
type Stroke struct {
	Code        string
	Shift, Ctrl bool
}

func supported(code string) bool {
	if len(code) == 4 && code[:3] == "Key" {
		return code[3] >= 'A' && code[3] <= 'Z'
	}

	if len(code) == 6 && code[:5] == "Digit" {
		return code[5] >= '0' && code[5] <= '9'
	}

	switch code {
	case "IMEOn", "IMEOff", "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "Backspace", "Delete", "Home", "End", "Enter", "Space", "Tab", "Escape", "PageUp", "PageDown", "Comma", "Period", "Slash", "Minus", "Equal":
		return true
	}

	return false
}

type Key struct {
	Code string
	Down bool
}

// Press は修飾状態を更新し、送信するキーがあるときだけ一打を返します。
func (k *Keyboard) Press(key Key) *Stroke {
	code, down := key.Code, key.Down
	switch code {
	case "ShiftLeft":
		k.leftShift = down
	case "ShiftRight":
		k.rightShift = down
	case "ControlLeft":
		k.leftCtrl = down
	case "ControlRight":
		k.rightCtrl = down
	default:
		if down && supported(code) {
			return &Stroke{code, k.leftShift || k.rightShift, k.leftCtrl || k.rightCtrl}
		}
	}

	return nil
}
