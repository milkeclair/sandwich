//go:build (linux || windows || darwin) && !android && cgo && integration

package vp9

import (
	"image"
	"testing"
	"time"

	"github.com/pion/rtp/codecs/vp9"
)

func TestPeriodicKeyframe(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 360))

	const fps = 30

	start := time.Now()
	for index := range 5 * fps {
		if len(encoder.compress(compression{frame: frame, fps: fps, kbps: 4000, now: start.Add(time.Duration(index) * time.Second / fps)})) == 0 {
			t.Fatal("定期更新前に圧縮が止まりました")
		}
	}

	var header vp9.Header
	if header.Unmarshal(encoder.compress(compression{frame: frame, fps: fps, kbps: 4000, now: start.Add(5 * time.Second)})) != nil || header.NonKeyFrame || header.ShowExistingFrame {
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

func TestPeriodicKeyframeInElapsedTime(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 360))
	start := time.Now()

	if len(encoder.compress(compression{frame: frame, fps: 30, kbps: 500, now: start})) == 0 {
		t.Fatal("初回の圧縮に失敗しました")
	}

	// 送出待ちで毎秒1枚しか圧縮できなくても実時間で更新する。
	for second := 1; second < 5; second++ {
		if len(encoder.compress(compression{frame: frame, fps: 30, kbps: 500, now: start.Add(time.Duration(second) * time.Second)})) == 0 {
			t.Fatal("定期更新前に圧縮が止まりました")
		}
	}

	var header vp9.Header
	if header.Unmarshal(encoder.compress(compression{frame: frame, fps: 30, kbps: 500, now: start.Add(5 * time.Second)})) != nil || header.NonKeyFrame || header.ShowExistingFrame {
		t.Fatal("実時間の5秒後にキーフレームが届きません")
	}
}
