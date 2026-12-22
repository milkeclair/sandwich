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
	draw(t, client, 173)
	data := codec.Encode(client.Frame().RGBA)
	decoded, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != image.Rect(0, 0, 641, 480) {
		t.Fatal("符号化した画面の寸法が一致しません")
	}
}
