package host

import (
	"testing"
	"time"

	"github.com/pion/rtcp"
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

func (stream *videoTrack) stamp(t *testing.T, at time.Time) uint32 {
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

	first := stream.stamp(t, start)
	for i := 1; i <= 60; i++ {
		stream.stamp(t, start.Add(time.Second*time.Duration(i)/60))
	}

	if ticks := stream.stamp(t, start.Add(2*time.Second)) - first; ticks != 180000 {
		t.Fatal(ticks)
	}
}

func TestMonitorResume(t *testing.T) {
	left, right := newTrack(nil), newTrack(nil)
	start := time.Now()
	first := left.stamp(t, start)
	right.stamp(t, start.Add(time.Second/60))

	if ticks := left.stamp(t, start.Add(3*time.Second)) - first; ticks != 270000 {
		t.Fatal(ticks)
	}
}

func TestEarlyResume(t *testing.T) {
	stream := newTrack(nil)
	now := time.Now()

	first := stream.stamp(t, now)
	if ticks := stream.stamp(t, now.Add(2*time.Millisecond)) - first; ticks != 180 {
		t.Fatal(ticks)
	}
}

func TestClockWrap(t *testing.T) {
	stream := newTrack(nil)
	start := time.Now()
	first := stream.stamp(t, start)

	const expected = 14*3600*videoClock - (1 << 32)
	if ticks := stream.stamp(t, start.Add(14*time.Hour)) - first; ticks != expected {
		t.Fatal(ticks)
	}
}

func TestKeyframeFeedback(t *testing.T) {
	const ssrc = 42
	pli := &rtcp.PictureLossIndication{MediaSSRC: ssrc}
	fir := &rtcp.FullIntraRequest{FIR: []rtcp.FIREntry{{SSRC: ssrc}}}

	if !keyframeRequested(pli, ssrc) || !keyframeRequested(fir, ssrc) {
		t.Fatal("PLIまたはFIRからのキーフレーム要求を認識できない")
	}
}

func TestKeyframeFeedbackOtherTrack(t *testing.T) {
	const ssrc = 42
	pli := &rtcp.PictureLossIndication{MediaSSRC: ssrc + 1}
	fir := &rtcp.FullIntraRequest{FIR: []rtcp.FIREntry{{SSRC: ssrc + 1}}}

	if keyframeRequested(pli, ssrc) || keyframeRequested(fir, ssrc) ||
		keyframeRequested(&rtcp.TransportLayerNack{MediaSSRC: ssrc}, ssrc) {
		t.Fatal("別トラックの要求またはNACKをキーフレーム要求として扱った")
	}
}
