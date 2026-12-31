//go:build windows && amd64

package input

import "testing"

func TestMatchedPosition(t *testing.T) {
	counts := motionCounts{}
	counts.recordPosition(Event{Kind: moveEvent, X: 48, Y: -72}, observation{valid: true, point: physicalPoint{X: 48, Y: -72}})

	if counts["moveMatched"] != 1 || len(counts) != 1 {
		t.Fatal(counts)
	}
}

func TestUnchangedPosition(t *testing.T) {
	counts := motionCounts{}
	counts.recordPosition(Event{Kind: moveEvent, X: 48, Y: -72}, observation{valid: true, point: physicalPoint{X: 48, Y: 72}})

	if counts["moveMismatch"] != 1 || len(counts) != 1 {
		t.Fatal(counts)
	}
}

func TestUnknownPosition(t *testing.T) {
	counts := motionCounts{}
	counts.recordPosition(Event{Kind: moveEvent}, observation{})

	if counts["moveUnreadable"] != 1 || len(counts) != 1 {
		t.Fatal(counts)
	}
}
