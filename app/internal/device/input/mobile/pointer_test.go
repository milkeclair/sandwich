package mobile

import (
	"image"
	"testing"
)

func TestImmediatePress(t *testing.T) {
	var p Pointer
	p.Button(image.Pt(100, 800), true)
	if item, _ := p.Next(); item.Kind != "down" {
		t.Fatal(item)
	}
}
func TestMoveBeforeRelease(t *testing.T) {
	var p Pointer
	p.Button(image.Pt(100, 800), true)
	p.Next()
	p.Move(image.Pt(100, 650))
	p.Move(image.Pt(100, 500))
	if item, _ := p.Next(); item.Kind != "move" || item.Y != 500 {
		t.Fatal(item)
	}
}
func TestReleaseOrder(t *testing.T) {
	var p Pointer
	p.Button(image.Pt(100, 800), true)
	p.Move(image.Pt(100, 700))
	p.Button(image.Pt(100, 200), false)
	p.Next()
	p.Next()
	if item, _ := p.Next(); item.Kind != "up" || item.Y != 200 {
		t.Fatal(item)
	}
}
func TestWheelDistance(t *testing.T) {
	var p Pointer
	p.Move(image.Pt(100, 800))
	p.Wheel(-120)
	p.Wheel(-120)
	if item, _ := p.Next(); item.Kind != "wheel" || item.Delta != -240 || item.Y != 800 {
		t.Fatal(item)
	}
}
func TestResetDrag(t *testing.T) {
	var p Pointer
	p.Button(image.Pt(100, 800), true)
	p.Reset()
	p.Next()
	p.Move(image.Pt(100, 600))
	if _, ok := p.Next(); ok {
		t.Fatal("停止後にも移動を送信")
	}
}
