//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"encoding/json"
	"image"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestConsentViewportOverWebRTC(t *testing.T) {
	link := connectBoards(t)
	publisher := consentPublisher{channel: link.local, control: consentControl{id: "test-prompt"}}
	defer publisher.clear()

	bounds := image.Rect(-8, 8, 0, 16)
	if err := publisher.read(consentFrame(t, capture.Display{Bounds: bounds})); err != nil {
		t.Fatal(err)
	}

	if err := publisher.send(t.Context()); err != nil {
		t.Fatal(err)
	}

	var header struct {
		Consent, Size, Width, Height, ConsentFrame int
		ConsentID                                  string
	}

	raw := waitValue(t, link.received)
	if json.Unmarshal([]byte(raw), &header) != nil || header.Consent != 1 || header.ConsentFrame != 1 || header.ConsentID != "test-prompt" || header.Width != bounds.Dx() || header.Height != bounds.Dy() || header.Size <= 0 {
		t.Fatal("確認ウィンドウのヘッダーが異なる", raw)
	}

	payload := waitValue(t, link.received)
	if len(payload) != header.Size {
		t.Fatal("ヘッダーのサイズと受信データが異なる")
	}

	frame, err := jpeg.Decode(strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}

	if frame.Bounds().Size() != bounds.Size() {
		t.Fatal("確認ウィンドウの範囲で受信できない")
	}
}
