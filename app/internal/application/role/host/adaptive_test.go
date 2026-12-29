package host

import (
	"image"
	"testing"
	"time"
)

func TestSustainedLoad(t *testing.T) {
	now := time.Now()
	size := resolution{original: 1080, pixels: image.Pt(1920, 1080)}

	load := pressure{start: now, frames: 40}
	if load.suggest(now.Add(time.Second), quality{fps: 60, size: size}) != 0 {
		t.Fatal("瞬間的な低下で解像度を変更")
	}

	load.frames = 40
	load.suggest(now.Add(2*time.Second), quality{fps: 60, size: size})

	load.frames = 40
	if got := load.suggest(now.Add(3*time.Second), quality{fps: 60, size: size}); got != 900 {
		t.Fatal(got)
	}
}

func TestRecovery(t *testing.T) {
	now := time.Now()
	size := resolution{limit: 720, original: 1080, pixels: image.Pt(1280, 720)}

	load := pressure{start: now, frames: 30, fast: 9}
	if got := load.suggest(now.Add(time.Second), quality{fps: 30, size: size}); got != 900 {
		t.Fatal(got)
	}
}

func TestNoHeadroom(t *testing.T) {
	now := time.Now()

	load := pressure{start: now, frames: 60, fast: 9, busy: time.Second}
	if got := load.suggest(now.Add(time.Second), quality{fps: 60, size: resolution{limit: 720, original: 1080}}); got != 720 {
		t.Fatal(got)
	}
}

func TestSuspended(t *testing.T) {
	now := time.Now()
	load := pressure{start: now, slow: 2}

	size := resolution{original: 1080, pixels: image.Pt(1920, 1080)}
	if got := load.suggest(now.Add(time.Minute), quality{fps: 60, size: size}); got != 0 {
		t.Fatal(got)
	}
}

func TestFastRecovery(t *testing.T) {
	now := time.Now()
	load := pressure{start: now, frames: 60, fast: 4}
	setting := quality{fps: 60, bps: 25_000_000, size: resolution{limit: 720, original: 1080}}

	if got := load.suggest(now.Add(time.Second), setting); got != 900 {
		t.Fatal("余裕のある回線で画質が戻らない", got)
	}
}

func TestBusyEncoder(t *testing.T) {
	now := time.Now()
	load := pressure{start: now, frames: 60, fast: 4, busy: time.Second}
	setting := quality{fps: 60, bps: 25_000_000, size: resolution{limit: 720, original: 1080}}

	if got := load.suggest(now.Add(time.Second), setting); got != 720 {
		t.Fatal("処理が追いつかないときに画質を上げた", got)
	}
}

func TestSlowViewer(t *testing.T) {
	now := time.Now()
	settings := quality{fps: 30, size: resolution{original: 1080, pixels: image.Pt(1920, 1080)}}
	fps := 7
	load := pressure{start: now, frames: 30, rendered: &fps}
	load.suggest(now.Add(time.Second), settings)
	load.frames = 30

	load.rendered = &fps
	if got := load.suggest(now.Add(2*time.Second), settings); got != 900 {
		t.Fatal(got)
	}
}

func TestIdleViewer(t *testing.T) {
	now := time.Now()
	fps := 1
	load := pressure{start: now, frames: 1, idle: 29, rendered: &fps, slow: 2}

	settings := quality{fps: 30, size: resolution{original: 1080, pixels: image.Pt(1920, 1080)}}
	if got := load.suggest(now.Add(time.Second), settings); got != 0 {
		t.Fatal(got)
	}
}

func TestOldPlayback(t *testing.T) {
	view := displays()
	view.shown = true
	view.Generation = 2
	var frames output
	cmd := command{
		Kind:       "playback",
		Generation: 1,
	}
	frames.control(cmd, controls{view: &view})

	if frames.sender.load.rendered != nil {
		t.Fatal("切り替え前の描画数が残った")
	}
}

func TestViewerAtThirty(t *testing.T) {
	now := time.Now()
	setting := quality{fps: 60, bps: 11_000_000, size: resolution{original: 1080, pixels: image.Pt(1920, 1080)}}
	drawn := 34

	load := pressure{start: now, frames: 60, rendered: &drawn, slow: 2}
	if got := load.suggest(now.Add(time.Second), setting); got != 0 {
		t.Fatal("送信できている画面が縮小された", got)
	}
}
