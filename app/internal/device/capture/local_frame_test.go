//go:build windows && amd64

package capture

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"math"
	"os"
	"testing"
)

func TestFrameRoundtrip(t *testing.T) {
	display := Display{ID: 17, Bounds: image.Rect(-8, -4, -4, 0)}
	pixels := image.NewRGBA(image.Rectangle{Max: display.Bounds.Size()})
	pixels.Pix[0], pixels.Pix[2] = 12, 98

	var wire bytes.Buffer
	if err := WriteLocalFrame(&wire, LocalFrame{Display: display, Pixels: pixels}); err != nil {
		t.Fatal(err)
	}

	wantHeader := []byte{
		1, 0, 0, 0, 17, 0, 0, 0,
		0xf8, 0xff, 0xff, 0xff, 0xfc, 0xff, 0xff, 0xff,
		0xfc, 0xff, 0xff, 0xff, 0, 0, 0, 0,
	}
	if !bytes.Equal(wire.Bytes()[:localFrameHeader], wantHeader) {
		t.Fatal("負の座標のワイヤ形式が変わった")
	}

	var decoded image.RGBA

	got, err := ReadLocalFrame(&wire, &decoded)
	if err != nil || got != display || decoded.Rect != pixels.Rect || !bytes.Equal(decoded.Pix, pixels.Pix) {
		t.Fatal("別画面の位置や色として解釈した", got, err)
	}
}

func TestInvalidFrames(t *testing.T) {
	var wire bytes.Buffer
	pixels := image.NewRGBA(image.Rect(0, 0, 2, 2))

	pixels.Pix[0] = 87
	if err := WriteLocalFrame(&wire, LocalFrame{Display: Display{ID: 1, Bounds: pixels.Rect}, Pixels: pixels}); err != nil {
		t.Fatal(err)
	}

	invalid := bytes.Clone(wire.Bytes())
	binary.LittleEndian.PutUint32(invalid[16:20], 8193)

	var decoded image.RGBA
	if _, err := ReadLocalFrame(bytes.NewReader(invalid), &decoded); !errors.Is(err, os.ErrInvalid) || decoded.Pix != nil {
		t.Fatal("範囲外の寸法を受け入れた", err)
	}

	if _, err := ReadLocalFrame(bytes.NewReader(wire.Bytes()[:localFrameHeader+1]), &decoded); !errors.Is(err, io.ErrUnexpectedEOF) || decoded.Pix[0] != 0 {
		t.Fatal("途中で切れたフレームを保持した", err)
	}
}

func TestReversedBounds(t *testing.T) {
	bounds := image.Rectangle{Min: image.Pt(math.MaxInt, 0), Max: image.Pt(math.MinInt, 1)}
	pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	var wire bytes.Buffer

	if err := WriteLocalFrame(&wire, LocalFrame{Display: Display{Bounds: bounds}, Pixels: pixels}); !errors.Is(err, os.ErrInvalid) || wire.Len() != 0 {
		t.Fatal("座標の差がオーバーフローする画面を送った", err)
	}
}
