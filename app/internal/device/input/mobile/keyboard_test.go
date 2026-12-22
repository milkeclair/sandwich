package mobile

import "testing"

func TestShift(t *testing.T) {
	var keys Keyboard
	keys.Press(Key{Code: "ShiftLeft", Down: true})

	if key := keys.Press(Key{Code: "KeyA", Down: true}); key == nil || !key.Shift {
		t.Fatal(key)
	}
}

func TestControlRelease(t *testing.T) {
	var keys Keyboard
	keys.Press(Key{Code: "ControlLeft", Down: true})
	keys.Press(Key{Code: "ControlLeft", Down: false})

	if keys.Press(Key{Code: "ArrowRight", Down: true}).Ctrl {
		t.Fatal("Ctrlが残留")
	}
}

func TestKeyUp(t *testing.T) {
	var keys Keyboard
	if keys.Press(Key{Code: "Digit2", Down: false}) != nil {
		t.Fatal("解放時に再入力")
	}
}

func TestReserved(t *testing.T) {
	var keys Keyboard
	if keys.Press(Key{Code: "F12", Down: true}) != nil {
		t.Fatal("停止キーを送信")
	}
}

func TestMissingCode(t *testing.T) {
	var keys Keyboard
	if keys.Press(Key{Code: "", Down: true}) != nil {
		t.Fatal("空のキーを送信")
	}
}
