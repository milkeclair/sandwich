package winconsole

import (
	"math"
	"testing"
)

func TestCoordinateBitsPreserveSignedPoints(t *testing.T) {
	const expected = 0x80000000ffffffff
	if got := packPoint(-1, math.MinInt32); got != expected {
		t.Fatalf("unexpected POINT representation: %#x", got)
	}
}

func TestHRESULTUsesLow32Bits(t *testing.T) {
	const accessDenied = 0x80070005

	highBits := ^uintptr(0) &^ uintptr(math.MaxUint32)
	if !HRESULT(highBits|accessDenied).Failed() || HRESULT(highBits|accessDenied) != accessDenied || HRESULT(highBits|1).Failed() {
		t.Fatal("HRESULT classification changed")
	}
}
