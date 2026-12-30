//go:build darwin && !ios && cgo

package input

/*
#include <Carbon/Carbon.h>
#include <ApplicationServices/ApplicationServices.h>
*/
import "C"

var macKeys = map[string]C.CGKeyCode{
	"IMEOn":        C.kVK_JIS_Kana,
	"IMEOff":       C.kVK_JIS_Eisu,
	"KeyA":         C.kVK_ANSI_A,
	"KeyS":         C.kVK_ANSI_S,
	"KeyD":         C.kVK_ANSI_D,
	"KeyF":         C.kVK_ANSI_F,
	"KeyH":         C.kVK_ANSI_H,
	"KeyG":         C.kVK_ANSI_G,
	"KeyZ":         C.kVK_ANSI_Z,
	"KeyX":         C.kVK_ANSI_X,
	"KeyC":         C.kVK_ANSI_C,
	"KeyV":         C.kVK_ANSI_V,
	"KeyB":         C.kVK_ANSI_B,
	"KeyQ":         C.kVK_ANSI_Q,
	"KeyW":         C.kVK_ANSI_W,
	"KeyE":         C.kVK_ANSI_E,
	"KeyR":         C.kVK_ANSI_R,
	"KeyY":         C.kVK_ANSI_Y,
	"KeyT":         C.kVK_ANSI_T,
	"Digit1":       C.kVK_ANSI_1,
	"Digit2":       C.kVK_ANSI_2,
	"Digit3":       C.kVK_ANSI_3,
	"Digit4":       C.kVK_ANSI_4,
	"Digit6":       C.kVK_ANSI_6,
	"Digit5":       C.kVK_ANSI_5,
	"Digit9":       C.kVK_ANSI_9,
	"Digit7":       C.kVK_ANSI_7,
	"Minus":        C.kVK_ANSI_Minus,
	"Digit8":       C.kVK_ANSI_8,
	"Digit0":       C.kVK_ANSI_0,
	"KeyO":         C.kVK_ANSI_O,
	"KeyU":         C.kVK_ANSI_U,
	"KeyI":         C.kVK_ANSI_I,
	"KeyP":         C.kVK_ANSI_P,
	"Enter":        C.kVK_Return,
	"KeyL":         C.kVK_ANSI_L,
	"KeyJ":         C.kVK_ANSI_J,
	"KeyK":         C.kVK_ANSI_K,
	"Comma":        C.kVK_ANSI_Comma,
	"Slash":        C.kVK_ANSI_Slash,
	"KeyN":         C.kVK_ANSI_N,
	"KeyM":         C.kVK_ANSI_M,
	"Period":       C.kVK_ANSI_Period,
	"Tab":          C.kVK_Tab,
	"Space":        C.kVK_Space,
	"Backspace":    C.kVK_Delete,
	"Escape":       C.kVK_Escape,
	"AltLeft":      C.kVK_Option,
	"AltRight":     C.kVK_RightOption,
	"MetaLeft":     C.kVK_Command,
	"MetaRight":    C.kVK_RightCommand,
	"ShiftLeft":    C.kVK_Shift,
	"ControlLeft":  C.kVK_Control,
	"ShiftRight":   C.kVK_RightShift,
	"ControlRight": C.kVK_RightControl,
	"Home":         C.kVK_Home,
	"PageUp":       C.kVK_PageUp,
	"Delete":       C.kVK_ForwardDelete,
	"End":          C.kVK_End,
	"PageDown":     C.kVK_PageDown,
	"ArrowLeft":    C.kVK_LeftArrow,
	"ArrowRight":   C.kVK_RightArrow,
	"ArrowDown":    C.kVK_DownArrow,
	"ArrowUp":      C.kVK_UpArrow,
}

func (k *keyboard) modifiers() C.CGEventFlags {
	var flags C.CGEventFlags
	if k.keys["ShiftLeft"] || k.keys["ShiftRight"] {
		flags |= C.kCGEventFlagMaskShift
	}
	if k.keys["ControlLeft"] || k.keys["ControlRight"] {
		flags |= C.kCGEventFlagMaskControl
	}
	if k.keys["AltLeft"] || k.keys["AltRight"] {
		flags |= C.kCGEventFlagMaskAlternate
	}
	if k.keys["MetaLeft"] || k.keys["MetaRight"] {
		flags |= C.kCGEventFlagMaskCommand
	}
	return flags
}
