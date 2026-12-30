//go:build windows && amd64

package input

import "testing"

func TestLeftShift(t *testing.T) {
	const pressed = true
	if stroke := keyPacket(lookup("ShiftLeft"), pressed); stroke.fields != ([4]uint32{0x2a0000, 8}) {
		t.Fatal(stroke)
	}
}

func TestRightShift(t *testing.T) {
	if stroke := keyPacket(lookup("ShiftRight"), released); stroke.fields != ([4]uint32{0x360000, 10}) {
		t.Fatal(stroke)
	}
}

func TestRightAlt(t *testing.T) {
	const pressed = true
	if stroke := keyPacket(lookup("AltRight"), pressed); stroke.fields != ([4]uint32{0x380000, 9}) {
		t.Fatal(stroke)
	}
}

func TestLeftAlt(t *testing.T) {
	if stroke := keyPacket(lookup("AltLeft"), released); stroke.fields != ([4]uint32{0x380000, 10}) {
		t.Fatal(stroke)
	}
}

func TestControlRelease(t *testing.T) {
	if stroke := keyPacket(lookup("ControlRight"), released); stroke.fields != ([4]uint32{0x1d0000, 11}) {
		t.Fatal(stroke)
	}
}

func TestMetaRelease(t *testing.T) {
	if stroke := keyPacket(lookup("MetaLeft"), released); stroke.fields != ([4]uint32{0x5b0000, 11}) {
		t.Fatal(stroke)
	}
}
