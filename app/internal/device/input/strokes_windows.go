//go:build windows && amd64

package input

import (
	"unicode/utf16"
	"unsafe"
)

func sendKeyStroke(code uint16, active func() bool) bool {
	if code == 0 {
		return false
	}

	var flags uint32
	if code >= 0x21 && code <= 0x2e {
		flags = 1
	}

	return sendInputBatch([]packet{
		{kind: 1, fields: [4]uint32{uint32(code), flags}},
		{kind: 1, fields: [4]uint32{uint32(code), flags | 2}},
	}, active)
}

func sendUnicodeStroke(character rune, active func() bool) bool {
	var units [2]uint16
	var packets [4]packet
	batch := packets[:0]

	for _, code := range utf16.AppendRune(units[:0], character) {
		pair := unicodePair(code)
		batch = append(batch, pair[:]...)
	}

	return sendInputBatch(batch, active)
}

func sendInputBatch(input []packet, active func() bool) bool {
	if !active() {
		return false
	}

	// 押下と解放を同じ呼び出しで送り、接続越しに押下状態を保持しない。
	count, _, _ := send.Call(uintptr(len(input)), uintptr(unsafe.Pointer(&input[0])), unsafe.Sizeof(input[0]))
	if count%2 != 0 && count < uintptr(len(input)) && active() {
		_ = inject(&input[count])
	}

	return count == uintptr(len(input))
}
