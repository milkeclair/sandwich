//go:build windows && amd64

package input

import "testing"

func TestRelativePacket(t *testing.T) {
	movement := relativePacket(Event{X: -12, Y: 40})
	if movement.kind != 0 || movement.fields != ([4]uint32{0xfffffff4, 40, 0, 1}) {
		t.Fatal(movement)
	}
}
