package host

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/pion/rtp"
)

type sink struct{}

func (sink) WriteRTP(*rtp.Packet) error { return nil }

func measuredSend(t *testing.T, size int) summary {
	t.Helper()
	sender := pacer{bps: targetBPS}
	defer sender.stop()

	metrics := &measurements{start: time.Now()}
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}

	frame := videoFrame{stream: newTrack(sink{}), encoded: append(key, make([]byte, size)...), captured: time.Now(), metrics: metrics}
	if err := sender.send(t.Context(), frame); err != nil {
		t.Fatal(err)
	}

	for sender.wait != nil {
		<-sender.wait

		if err := sender.flush(t.Context()); err != nil {
			t.Fatal(err)
		}
	}

	return metrics.report(time.Now())
}

func TestPacingWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		report := measuredSend(t, 8*mtu)
		if report["writeUsMean"] == 0 || report["paceUsMean"] != report["writeUsMean"] {
			t.Fatal("複数の送出待ちが合計されていません", report)
		}
	})
}

func TestImmediateSend(t *testing.T) {
	report := measuredSend(t, 1)
	if elapsed, ok := report["paceUsMax"]; !ok || elapsed != 0 {
		t.Fatal("待たずに送った区間が欠測になっています", report)
	}
}

func TestPendingReport(t *testing.T) {
	frames := output{metrics: &measurements{start: time.Now()}}
	frames.sender.wait = make(chan time.Time)
	frames.tick()
	frames.tick()
	frames.tick()

	report := frames.metrics.report(time.Now())
	if report["hostCoalesced"] != 2 || report["hostBuffered"] != 2 {
		t.Fatal("送出中にまとめた取得要求を識別できません", report)
	}
}

func TestBufferReport(t *testing.T) {
	metrics := measurements{start: time.Now(), buffered: 3, coalesced: 2}

	report := metrics.report(time.Now())
	if report["hostBackpressure"] != 3 || report["hostBuffered"] != 5 {
		t.Fatal("バッファ上限で見送った取得要求と合計が一致しません", report)
	}
}

func TestWaitReset(t *testing.T) {
	metrics := measurements{start: time.Now(), buffered: 1, coalesced: 1}
	metrics.record(timings{}, sample{wait: time.Millisecond, write: time.Millisecond})
	metrics.report(time.Now())

	report := metrics.report(time.Now())
	if _, exists := report["paceUsMax"]; exists || report["hostBuffered"] != 0 {
		t.Fatal("前の区間の待機記録が残りました", report)
	}
}
