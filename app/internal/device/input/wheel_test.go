//go:build (darwin && !ios && cgo) || (windows && amd64) || (linux && !android && cgo)

package input

import "testing"

func TestFineWheel(t *testing.T) {
	delta := Event{Kind: "wheel", Code: "pixel", Y: -1}
	if !delta.validWheel() {
		t.Fatal("小さな移動を受け取れません")
	}
}

func TestWheelBound(t *testing.T) {
	delta := Event{Kind: "wheel", Code: "pixel", Y: wheelStep + 1}
	if delta.validWheel() {
		t.Fatal("上限を超える移動を受け取りました")
	}
}

func TestWheelZero(t *testing.T) {
	delta := Event{Kind: "wheel", Code: "pixel"}
	if delta.validWheel() {
		t.Fatal("移動量ゼロを受け取りました")
	}
}

func TestWheelLegacy(t *testing.T) {
	delta := Event{Kind: "wheel", Y: -wheelStep}
	if !delta.validWheel() {
		t.Fatal("従来の1目盛りを受け取れません")
	}
}

func TestWheelUnit(t *testing.T) {
	delta := Event{Kind: "wheel", Y: 1}
	if delta.validWheel() {
		t.Fatal("単位のない端数を受け取りました")
	}
}
