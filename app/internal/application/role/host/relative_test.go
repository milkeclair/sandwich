package host

import "testing"

func TestRelativeMotion(t *testing.T) {
	view := displays()
	view.Index = 1

	event, ok := view.event(command{Relative: true, Kind: moveInput, X: -12, Y: 40})
	if !ok || event.X != -12 || event.Y != 40 || !event.Relative || event.Monitor != 2 {
		t.Fatal(event)
	}
}

func TestStaleMotion(t *testing.T) {
	view := displays()

	view.Generation = 2
	if _, ok := view.event(command{Relative: true, Kind: moveInput, X: 32, Generation: 1}); ok {
		t.Fatal("切替前の相対移動を受理した")
	}
}

func TestOversizedMotion(t *testing.T) {
	if _, ok := displays().event(command{Relative: true, Kind: moveInput, X: 32768}); ok {
		t.Fatal("移動量の上限を超えた")
	}
}

func TestRelativePress(t *testing.T) {
	event, ok := displays().event(command{Relative: true, Kind: buttonInput, Code: "left", Down: true})
	if !ok || !event.Relative || !event.Down || event.Code != "left" {
		t.Fatal(event)
	}
}
