//go:build windows && amd64 && cgo

package host

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestConsentSupport(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	change := consentSwitch{pause: cancel}

	if change.desktopLost() || ctx.Err() != nil || change.lost.Load() {
		t.Fatal("UAC 非対応の共有で切り替えを開始した")
	}

	change.enable(true)
	change.enable(false)

	if !change.resume {
		t.Fatal("同じ操作端末の復帰対応を維持できなかった")
	}

	if !change.desktopLost() || ctx.Err() == nil || !change.lost.Load() {
		t.Fatal("UAC 切り替え前に通常共有を停止できなかった")
	}
}

func TestViewportPinning(t *testing.T) {
	bounds := image.Rect(-8, 8, 0, 16)
	publisher := consentPublisher{}
	defer publisher.clear()

	if err := publisher.read(consentFrame(t, capture.Display{Bounds: bounds})); err != nil {
		t.Fatal(err)
	}

	want := color.RGBA{R: 195, G: 42, B: 17, A: 255}
	if publisher.display.Bounds != bounds || publisher.frame.RGBAAt(0, 0) != want {
		t.Fatal("UAC フレームの物理位置または色の読み取りが異なる")
	}

	for _, display := range []capture.Display{
		{ID: 1, Bounds: bounds},
		{Bounds: bounds.Add(image.Pt(1, 0))},
	} {
		if err := publisher.read(consentFrame(t, display)); !errors.Is(err, os.ErrInvalid) {
			t.Fatalf("別の画面または位置へ切り替えた: %v", err)
		}
	}
}

func consentFrame(t *testing.T, display capture.Display) *bytes.Buffer {
	t.Helper()

	frame := image.NewRGBA(image.Rectangle{Max: display.Bounds.Size()})
	for i := 0; i < len(frame.Pix); i += 4 {
		copy(frame.Pix[i:i+4], []byte{17, 42, 195, 0})
	}

	var wire bytes.Buffer
	if err := capture.WriteLocalFrame(&wire, capture.LocalFrame{Display: display, Pixels: frame}); err != nil {
		t.Fatal(err)
	}

	return &wire
}
