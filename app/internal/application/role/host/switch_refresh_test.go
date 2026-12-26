//go:build cgo && (windows || darwin || linux) && !android

package host

import (
	"image"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/pion/rtp/codecs/vp9"
)

func refreshOutput(t *testing.T) *output {
	t.Helper()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 360))
	source := &vp9Source{frame: func(capture.Display) *image.RGBA { return frame }}
	t.Cleanup(source.reset)
	stream := &video{source: source}
	stream.codec = "VP9"
	stream.requests = make([]atomic.Bool, 2)
	stream.setRate(30)
	stream.request(0)
	frames := &output{video: stream}
	frames.last = frames.capture(displays()).encoded

	return frames
}

func (frames *output) checkDelta(t *testing.T, view selection) {
	t.Helper()
	var header vp9.Header
	first := frames.capture(view)

	if header.Unmarshal(first.encoded) != nil || header.NonKeyFrame {
		t.Fatal("切替直後に独立したフレームがありません")
	}

	frames.last = first.encoded
	time.Sleep(500 * time.Millisecond)
	next := frames.capture(view)

	if header.Unmarshal(next.encoded) != nil || !header.NonKeyFrame {
		t.Fatal("切替前の要求で全画面を二重に送っています", len(first.encoded), len(next.encoded))
	}
}

func TestMonitorRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		frames := refreshOutput(t)
		view := displays()
		view.shown = true
		frames.video.request(1)
		target := controls{view: &view, screens: func() capture.Layout { return view.Layout }, apply: func(input.Event) {}}

		if frames.selectScreen(screenChange{position: coordinates{Screen: 1}}, target) != "" {
			t.Fatal("画面を変更できません")
		}

		frames.checkDelta(t, view)
	})
}

func TestRateRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		frames := refreshOutput(t)
		frames.video.request(0)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		frames.configure(command{Kind: "rate", FPS: 60}, playback{view: displays(), ticker: ticker})

		frames.checkDelta(t, displays())
	})
}

func TestNewRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		frames := refreshOutput(t)
		frames.video.request(0)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		frames.configure(command{Kind: "rate", FPS: 60}, playback{view: displays(), ticker: ticker})
		frames.last = frames.capture(displays()).encoded
		frames.video.request(0)
		time.Sleep(500 * time.Millisecond)
		next := frames.capture(displays())

		var header vp9.Header
		if header.Unmarshal(next.encoded) != nil || header.NonKeyFrame {
			t.Fatal("切り替え後の要求が失われました")
		}
	})
}
