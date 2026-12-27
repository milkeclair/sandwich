package capture

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"io"
	"os"
	"testing"
)

func TestLocalFramePreservesDisplayAndBGRA(t *testing.T) {
	display := Display{ID: 17, Bounds: image.Rect(-8, -4, -4, 0)}
	pixels := image.NewRGBA(image.Rectangle{Max: display.Bounds.Size()})
	pixels.Pix[0], pixels.Pix[2] = 12, 98

	var wire bytes.Buffer
	if err := WriteLocalFrame(&wire, display, pixels); err != nil {
		t.Fatal(err)
	}

	var decoded image.RGBA

	got, err := ReadLocalFrame(&wire, &decoded)
	if err != nil || got != display || decoded.Rect != pixels.Rect || !bytes.Equal(decoded.Pix, pixels.Pix) {
		t.Fatal("別画面の位置や色として解釈した", got, err)
	}
}

func TestLocalFrameRejectsInvalidHeaderAndTruncatedImage(t *testing.T) {
	var wire bytes.Buffer
	pixels := image.NewRGBA(image.Rect(0, 0, 2, 2))

	pixels.Pix[0] = 87
	if err := WriteLocalFrame(&wire, Display{ID: 1, Bounds: pixels.Rect}, pixels); err != nil {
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
