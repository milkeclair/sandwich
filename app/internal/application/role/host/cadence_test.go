package host

import (
	"image"
	"testing"
	"time"
)

func TestFixedBudget(t *testing.T) {
	original := image.Pt(1920, 1080)

	setting := quality{size: resolution{limit: 720, fixed: true}, fps: 60, bps: 1_000_000}
	if got := setting.encoderRate(original); got != 4_423_680 {
		t.Fatal(got)
	}
}

func TestOriginalBudget(t *testing.T) {
	setting := quality{size: resolution{fixed: true}, fps: 30, bps: 1_000_000}
	if got := setting.encoderRate(image.Pt(1080, 1920)); got != 4_976_640 {
		t.Fatal(got)
	}
}

func TestAutomaticBudget(t *testing.T) {
	setting := quality{size: resolution{limit: 720}, fps: 60, bps: 1_000_000}
	if got := setting.encoderRate(image.Pt(1920, 1080)); got != setting.bps {
		t.Fatal(got)
	}
}

func (c *cadence) simulate(start time.Time, rate int) int {
	const interval = time.Second / 60
	cost := frameCost{bytes: 20000, bps: rate, interval: interval}
	sent := 0

	for range 60 {
		if !start.Before(c.next) {
			c.charge(start, cost)
			sent++
		}

		start = start.Add(interval)
	}

	return sent
}

func TestQualityThrottle(t *testing.T) {
	var pacing cadence
	if sent := pacing.simulate(time.Now(), 2_400_000); sent != 15 {
		t.Fatal(sent)
	}
}

func TestQualityRecovery(t *testing.T) {
	var pacing cadence
	now := time.Now()
	pacing.simulate(now, 2_400_000)

	if sent := pacing.simulate(now.Add(time.Second), 12_000_000); sent != 60 {
		t.Fatal(sent)
	}
}

func TestQualityMode(t *testing.T) {
	view := displays()
	view.shown = true
	frames := output{size: resolution{limit: 720}}
	frames.configure(command{Kind: "quality", Fixed: true, Generation: view.Generation}, playback{view: view})

	if !frames.size.fixed || frames.size.limit != 720 {
		t.Fatal(frames.size)
	}
}

func TestFixedSuggestion(t *testing.T) {
	now := time.Now()
	load := pressure{start: now, frames: 1, slow: 4}

	size := resolution{pixels: image.Pt(1920, 1080), limit: 1080, fixed: true}
	if got := load.suggest(now.Add(time.Second), quality{fps: 60, size: size}); got != 1080 {
		t.Fatal(got)
	}
}

func TestLargeFrame(t *testing.T) {
	var pacing cadence
	now := time.Now()
	cost := frameCost{bytes: 200_000, bps: 1_500_000, encoder: 4_423_680, interval: time.Second / 60}
	pacing.charge(now, cost)

	if pacing.next.After(now.Add(150 * time.Millisecond)) {
		t.Fatal("送出後の次の取得を過剰に遅らせた")
	}
}

func TestStaleQuality(t *testing.T) {
	view := displays()
	view.Generation = 2
	view.shown = true
	var frames output
	frames.configure(command{Kind: "quality", Fixed: true, Generation: 1}, playback{view: view})

	if frames.size.fixed {
		t.Fatal("以前のモニターの設定が残った")
	}
}
