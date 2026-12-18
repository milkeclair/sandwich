package host

import (
	"testing"
	"time"
)

func TestFastRate(t *testing.T) {
	v := video{codec: "VP9"}
	if !v.setRate(60) || v.interval != time.Second/60 {
		t.Fatal(v.interval)
	}
}

func TestNormalRate(t *testing.T) {
	v := video{codec: "VP9"}
	v.setRate(60)
	if !v.setRate(30) || v.interval != time.Second/30 {
		t.Fatal(v.interval)
	}
}

func TestInvalidRate(t *testing.T) {
	v := video{codec: "VP9"}
	v.setRate(30)
	if v.setRate(120) || v.interval != time.Second/30 {
		t.Fatal(v.interval)
	}
}

func TestFirstFrame(t *testing.T) {
	v := video{next: make([]time.Time, 2), interval: time.Second / 30}
	if gap := v.gap(1, time.Now()); gap != 0 {
		t.Fatal(gap)
	}
}

func TestContinuousFrames(t *testing.T) {
	v := video{next: make([]time.Time, 1), interval: time.Second / 30}
	start := time.Now()
	v.gap(0, start)
	if gap := v.gap(0, start.Add(2*v.interval)); gap != 0 {
		t.Fatal(gap)
	}
}

func TestMonitorResume(t *testing.T) {
	stream := video{next: make([]time.Time, 2), interval: time.Second / 60}
	start := time.Now()
	stream.gap(0, start)
	next := start.Add(stream.interval)
	stream.gap(1, next)
	stream.interval = time.Second / 30
	if gap := stream.gap(0, next.Add(3*time.Second)); gap != 3*time.Second {
		t.Fatal(gap)
	}
}

func TestEarlyResume(t *testing.T) {
	v := video{next: make([]time.Time, 2), interval: time.Second / 30}
	start := time.Now()
	v.gap(0, start)
	v.gap(1, start.Add(time.Millisecond))
	if gap := v.gap(0, start.Add(2*time.Millisecond)); gap != 0 {
		t.Fatal(gap)
	}
}
