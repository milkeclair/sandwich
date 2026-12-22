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

func stamp(t *testing.T, stream *videoTrack, at time.Time) uint32 {
	t.Helper()

	packets := stream.split([]byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}, at)
	if len(packets) != 1 {
		t.Fatal("パケット数", len(packets))
	}

	return packets[0].Timestamp
}

func TestContinuousFrames(t *testing.T) {
	stream := newTrack(nil)
	start := time.Now()

	first := stamp(t, stream, start)
	for i := 1; i <= 60; i++ {
		stamp(t, stream, start.Add(time.Second*time.Duration(i)/60))
	}

	if ticks := stamp(t, stream, start.Add(2*time.Second)) - first; ticks != 180000 {
		t.Fatal(ticks)
	}
}

func TestMonitorResume(t *testing.T) {
	left, right := newTrack(nil), newTrack(nil)
	start := time.Now()
	first := stamp(t, left, start)
	stamp(t, right, start.Add(time.Second/60))

	if ticks := stamp(t, left, start.Add(3*time.Second)) - first; ticks != 270000 {
		t.Fatal(ticks)
	}
}

func TestEarlyResume(t *testing.T) {
	stream := newTrack(nil)
	now := time.Now()

	first := stamp(t, stream, now)
	if ticks := stamp(t, stream, now.Add(2*time.Millisecond)) - first; ticks != 180 {
		t.Fatal(ticks)
	}
}

func TestClockWrap(t *testing.T) {
	stream := newTrack(nil)
	start := time.Now()
	first := stamp(t, stream, start)

	const expected = 14*3600*videoClock - (1 << 32)
	if ticks := stamp(t, stream, start.Add(14*time.Hour)) - first; ticks != expected {
		t.Fatal(ticks)
	}
}
