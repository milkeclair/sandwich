//go:build freerdp && cgo && freerdp_static && !android && !ios

package rdp

import (
	"bytes"
	"image"
	"image/jpeg"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/media/codec"
)

func TestJPEG(t *testing.T) {
	client := display(t)
	client.draw(t, 173)
	encoded := codec.Encode(client.Frame().RGBA)

	decoded, err := jpeg.Decode(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}

	if decoded.Bounds() != image.Rect(0, 0, 641, 480) {
		t.Fatal("符号化した画面の寸法が一致しません")
	}
}
