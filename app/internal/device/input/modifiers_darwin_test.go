//go:build darwin && !ios && cgo

package input

import "testing"

func TestOptionFlag(t *testing.T) {
	device := keyboard{keys: map[string]bool{"AltRight": true}}
	const option = 1 << 19

	if device.modifiers() != option {
		t.Fatal("右Optionが次の入力に付かない")
	}
}

func TestCommandFlag(t *testing.T) {
	device := keyboard{keys: map[string]bool{"MetaLeft": true}}
	const command = 1 << 20

	if device.modifiers() != command {
		t.Fatal("左Commandが次の入力に付かない")
	}
}

func TestOptionSides(t *testing.T) {
	if macKeys["AltLeft"] != 58 || macKeys["AltRight"] != 61 {
		t.Fatal("Optionの左右を識別できない")
	}
}

func TestCommandSides(t *testing.T) {
	if macKeys["MetaLeft"] != 55 || macKeys["MetaRight"] != 54 {
		t.Fatal("Commandの左右を識別できない")
	}
}
