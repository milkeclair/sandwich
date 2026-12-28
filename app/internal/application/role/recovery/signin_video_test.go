//go:build windows && amd64 && cgo

package recovery

import (
	"bytes"
	"errors"
	"image"
	"io"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/rtp/codecs/vp9"
)

func TestDisplayEncoding(t *testing.T) {
	var wire bytes.Buffer
	primary := capture.Display{ID: 1, Bounds: image.Rect(0, 0, 64, 64)}
	secondary := capture.Display{ID: 2, Bounds: image.Rect(64, 0, 128, 64)}

	frame := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for _, display := range []capture.Display{primary, secondary, primary, secondary, primary} {
		if err := capture.WriteLocalFrame(&wire, capture.LocalFrame{Display: display, Pixels: frame}); err != nil {
			t.Fatal(err)
		}
	}

	check := func(screen capture.Display, expected int) {
		t.Helper()
		count := 0

		err := EncodeConsoleVideo(t.Context(), LoginVideo{Local: io.NopCloser(bytes.NewReader(wire.Bytes())), Screen: screen, Send: func(encoded []byte) error {
			if len(encoded) == 0 {
				t.Error("圧縮フレームが空です")
			}

			if count == 0 {
				checkInitialKeyframe(t, encoded)
			}

			count++

			return nil
		}})
		if !errors.Is(err, io.EOF) || count != expected {
			t.Fatalf("対象画面の %d 枚を圧縮できなかった: %d, %v", expected, count, err)
		}
	}
	check(secondary, 2)
	check(capture.Display{}, 3)
}

func checkInitialKeyframe(t *testing.T, encoded []byte) {
	t.Helper()

	var header vp9.Header
	if header.Unmarshal(encoded) != nil || header.NonKeyFrame || header.Profile != 0 || header.FrameSize == nil ||
		header.FrameSize.FrameWidthMinus1 != 63 || header.FrameSize.FrameHeightMinus1 != 63 {
		t.Error("選択画面の寸法に対応する VP9 プロファイル0のキーフレームを取得できません")
	}
}
