package platform

import (
	"errors"
	"image"
	"os"
	"testing"
)

func TestPhysicalSignInFrameKeepsCurrentPixels(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixels.Pix[0] = 1

	frame, err := physicalSignInFrame(t.Context(), func() bool { return true }, func() *image.RGBA {
		return pixels
	})
	if err != nil || frame != pixels || frame.Pix[0] != 1 {
		t.Fatal("同じサインイン画面のフレームを取り出せなかった", err)
	}
}

func TestPhysicalSignInFrameDiscardsCaptureAfterDesktopChange(t *testing.T) {
	active := true
	pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixels.Pix[0] = 1

	frame, err := physicalSignInFrame(t.Context(), func() bool { return active }, func() *image.RGBA {
		active = false

		return pixels
	})
	if frame != nil || !errors.Is(err, os.ErrPermission) || pixels.Pix[0] != 0 {
		t.Fatal("切り替わった後にフレームが残った", frame, err)
	}
}

func TestPhysicalSignInFrameDoesNotCaptureAnotherDesktop(t *testing.T) {
	frame, err := physicalSignInFrame(t.Context(), func() bool { return false }, func() *image.RGBA {
		t.Fatal("サインイン画面以外を取得した")

		return nil
	})
	if frame != nil || !errors.Is(err, os.ErrPermission) {
		t.Fatal("サインイン画面以外で取得を継続した", err)
	}
}
