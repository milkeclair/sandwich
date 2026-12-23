package vnc

import "strings"

// RFBは物理キー番号ではなく、修飾後の文字に対応するX11のキーシンボルを送る。
func keysym(code string, shift bool) uint32 {
	if letter, ok := strings.CutPrefix(code, "Key"); ok && len(letter) == 1 && letter[0] >= 'A' && letter[0] <= 'Z' {
		if shift {
			return uint32(letter[0])
		}

		return uint32(letter[0] + 'a' - 'A')
	}

	if digit, ok := strings.CutPrefix(code, "Digit"); ok && len(digit) == 1 && digit[0] >= '0' && digit[0] <= '9' {
		if shift {
			return uint32(")!@#$%^&*("[digit[0]-'0'])
		}

		return uint32(digit[0])
	}

	if pair, ok := symbols[code]; ok {
		if shift {
			return uint32(pair[1])
		}

		return uint32(pair[0])
	}

	return special[code]
}

var symbols = map[string]string{
	"Comma": ",<", "Period": ".>", "Minus": "-_", "Slash": "/?",
	"Equal": "=+", "BracketLeft": "[{", "BracketRight": "]}", "Backslash": "\\|",
	"Semicolon": ";:", "Quote": "'\"", "Backquote": "\x60~",
}

const (
	keySpace        = 0x20
	keyBackspace    = 0xff08
	keyTab          = 0xff09
	keyEnter        = 0xff0d
	keyEscape       = 0xff1b
	keyHome         = 0xff50
	keyArrowLeft    = 0xff51
	keyArrowUp      = 0xff52
	keyArrowRight   = 0xff53
	keyArrowDown    = 0xff54
	keyPageUp       = 0xff55
	keyPageDown     = 0xff56
	keyEnd          = 0xff57
	keyShiftLeft    = 0xffe1
	keyShiftRight   = 0xffe2
	keyControlLeft  = 0xffe3
	keyControlRight = 0xffe4
	keyDelete       = 0xffff
)

var special = map[string]uint32{
	"Space":        keySpace,
	"Backspace":    keyBackspace,
	"Tab":          keyTab,
	"Enter":        keyEnter,
	"Escape":       keyEscape,
	"Home":         keyHome,
	"ArrowLeft":    keyArrowLeft,
	"ArrowUp":      keyArrowUp,
	"ArrowRight":   keyArrowRight,
	"ArrowDown":    keyArrowDown,
	"PageUp":       keyPageUp,
	"PageDown":     keyPageDown,
	"End":          keyEnd,
	"ShiftLeft":    keyShiftLeft,
	"ShiftRight":   keyShiftRight,
	"ControlLeft":  keyControlLeft,
	"ControlRight": keyControlRight,
	"Delete":       keyDelete,
}
