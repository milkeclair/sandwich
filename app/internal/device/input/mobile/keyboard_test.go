package mobile

import "testing"

func TestShift(t *testing.T) {
	var keys Keyboard
	keys.Press("ShiftLeft", true)

	if key := keys.Press("KeyA", true); key == nil || !key.Shift {
		t.Fatal(key)
	}
}

func TestControlRelease(t *testing.T) {
	var keys Keyboard
	keys.Press("ControlLeft", true)
	keys.Press("ControlLeft", false)

	if keys.Press("ArrowRight", true).Ctrl {
		t.Fatal("Ctrlが残留")
	}
}

func TestKeyUp(t *testing.T) {
	var keys Keyboard
	if keys.Press("Digit2", false) != nil {
		t.Fatal("解放時に再入力")
	}
}

func TestReserved(t *testing.T) {
	var keys Keyboard
	if keys.Press("F12", true) != nil {
		t.Fatal("停止キーを送信")
	}
}

func TestMissingCode(t *testing.T) {
	var keys Keyboard
	if keys.Press("", true) != nil {
		t.Fatal("空のキーを送信")
	}
}
