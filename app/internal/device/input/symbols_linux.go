//go:build linux && !android && cgo

package input

import "strings"

// 仮想キーボードの配列はUSで固定。実際のShiftの押下状態は記号入力後に戻す。
func (d *wayland) typeSymbol(value rune) bool {
	const shifted = "~!@#$%^&*()_+{}|:\"<>?"
	const base = "`1234567890-=[]\\;',./"
	const left = 0xffe1
	const right = 0xffe2
	index := strings.IndexRune(shifted, value)
	held := d.keys[left] || d.keys[right]

	if value == '¥' {
		value = '\\'
	}

	if index >= 0 {
		value = rune(base[index])

		if !held {
			if !d.key(left, 1) {
				return false
			}

			defer d.key(left, 0)
		}
	} else if held {
		if d.keys[left] {
			d.key(left, 0)
			defer d.key(left, 1)
		}

		if d.keys[right] {
			d.key(right, 0)
			defer d.key(right, 1)
		}
	}

	return d.key(value, 1) && d.key(value, 0)
}
