package mobile

import (
	"image"
	"testing"
)

const (
	pressed  = true
	released = false
)

func TestImmediatePress(t *testing.T) {
	var pointer Pointer
	pointer.Button(image.Pt(100, 800), pressed)

	if item, _ := pointer.Next(); item.Kind != "down" {
		t.Fatal(item)
	}
}

func TestMoveBeforeRelease(t *testing.T) {
	var pointer Pointer
	pointer.Button(image.Pt(100, 800), pressed)
	pointer.Next()
	pointer.Move(image.Pt(100, 650))
	pointer.Move(image.Pt(100, 500))

	if item, _ := pointer.Next(); item.Kind != "move" || item.Y != 500 {
		t.Fatal(item)
	}
}

func TestReleaseOrder(t *testing.T) {
	var pointer Pointer
	pointer.Button(image.Pt(100, 800), pressed)
	pointer.Move(image.Pt(100, 700))
	pointer.Button(image.Pt(100, 200), released)
	pointer.Next()
	pointer.Next()

	if item, _ := pointer.Next(); item.Kind != "up" || item.Y != 200 {
		t.Fatal(item)
	}
}

func TestWheelDistance(t *testing.T) {
	var pointer Pointer
	pointer.Move(image.Pt(100, 800))
	pointer.Wheel(-120)
	pointer.Wheel(-120)

	if item, _ := pointer.Next(); item.Kind != "wheel" || item.Delta != -240 || item.Y != 800 {
		t.Fatal(item)
	}
}

func TestResetDrag(t *testing.T) {
	var pointer Pointer
	pointer.Button(image.Pt(100, 800), pressed)
	pointer.Reset()
	pointer.Next()
	pointer.Move(image.Pt(100, 600))

	if _, ok := pointer.Next(); ok {
		t.Fatal("停止後にも移動を送信")
	}
}

func TestLongPress(t *testing.T) {
	var pointer Pointer
	pointer.Hold(image.Pt(20, 40))

	if item, _ := pointer.Next(); item != (Gesture{Kind: "hold", X: 20, Y: 40}) {
		t.Fatal(item)
	}
}

func TestHoldDuringDrag(t *testing.T) {
	var pointer Pointer
	pointer.Button(image.Pt(5, 10), pressed)
	pointer.Next()
	pointer.Hold(image.Pt(20, 40))

	if item, ok := pointer.Next(); ok {
		t.Fatal(item)
	}
}
