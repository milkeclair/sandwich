//go:build linux && !android && cgo

package input

// 仮想キーボードの固定US配列ではShift+2。利用者が押しているShiftは解放しない。
func (d *wayland) atSign() bool {
	const shiftLeft = 0xffe1
	const shiftRight = 0xffe2
	held := d.keys[shiftLeft] || d.keys[shiftRight]
	if !held && !d.key(shiftLeft, 1) {
		return false
	}
	sent := d.key('2', 1) && d.key('2', 0)
	if !held {
		return d.key(shiftLeft, 0) && sent
	}
	return sent
}
