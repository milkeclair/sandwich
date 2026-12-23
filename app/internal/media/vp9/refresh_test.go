//go:build (linux || windows || darwin) && !android && cgo && integration

package vp9

import (
	"image"
	"testing"

	"github.com/pion/rtp/codecs/vp9"
)

func TestPeriodicKeyframe(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 360))

	const fps = 30
	for range 5 * fps {
		if len(encoder.Encode(frame, fps)) == 0 {
			t.Fatal("定期更新前に圧縮が止まりました")
		}
	}

	var header vp9.Header
	if header.Unmarshal(encoder.Encode(frame, fps)) != nil || header.NonKeyFrame || header.ShowExistingFrame {
		t.Fatal("5秒後にキーフレームが届きません")
	}
}

func TestDeltaAfterRefresh(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 360))

	if len(encoder.Encode(frame, 60)) == 0 {
		t.Fatal("初回の圧縮に失敗しました")
	}

	encoder.RequestKeyframe()

	if len(encoder.Encode(frame, 60)) == 0 {
		t.Fatal("復旧要求に応答できません")
	}

	var header vp9.Header
	if header.Unmarshal(encoder.Encode(frame, 60)) != nil || !header.NonKeyFrame {
		t.Fatal("復旧後に差分圧縮へ戻りません")
	}
}
