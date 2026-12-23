//go:build freerdp && cgo && freerdp_static

package rdp

import (
	"image"
	"math"
	"testing"
)

func TestNegativeX(t *testing.T) {
	probe := interactive(t)

	pointer := controls{point: image.Pt(-1, 0)}
	if pointer.mouse(probe.client.instance.context.input, 0) {
		t.Fatal("負のX座標を送信しました")
	}
}

func TestOversizeY(t *testing.T) {
	probe := interactive(t)

	pointer := controls{point: image.Pt(0, math.MaxUint16+1)}
	if pointer.mouse(probe.client.instance.context.input, 0) {
		t.Fatal("16ビットを超えるY座標を送信しました")
	}
}
