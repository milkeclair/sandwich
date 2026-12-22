package vnc

import (
	"errors"
	"image"
	"math"
	"testing"
)

func TestLargestCoordinate(t *testing.T) {
	var raw [4]byte
	if err := putPair(raw[:], image.Pt(math.MaxUint16, 0)); err != nil {
		t.Fatal(err)
	}

	if raw != [4]byte{255, 255, 0, 0} {
		t.Fatalf("最大座標が異なります: %x", raw)
	}
}

func TestNegativeCoordinate(t *testing.T) {
	var raw [4]byte
	if err := putPair(raw[:], image.Pt(0, -1)); !errors.Is(err, ErrProtocol) {
		t.Fatalf("負の座標を拒否できません: %v", err)
	}
}

func TestCoordinateOverflow(t *testing.T) {
	var raw [4]byte
	if err := putPair(raw[:], image.Pt(math.MaxUint16+1, 0)); !errors.Is(err, ErrProtocol) {
		t.Fatalf("座標が折り返されました: %v", err)
	}
}
