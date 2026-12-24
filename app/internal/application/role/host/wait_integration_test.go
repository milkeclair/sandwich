//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"testing"
	"time"
)

func TestPacingLoop(t *testing.T) {
	stream, receiver := videoLoop(t)
	received := receiver.received
	sender := pacer{bps: targetBPS}
	defer sender.stop()
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	frame := videoFrame{stream: stream.tracks[0], encoded: key, captured: time.Now()}
	sender.writeFrame(t, frame)
	readFrame(t, received)

	frame.captured = time.Now()
	frame.encoded = append(key, make([]byte, 24000)...)
	frame.metrics = &measurements{start: frame.captured}
	sender.writeFrame(t, frame)
	readFrame(t, received)

	report := frame.metrics.report(time.Now())
	t.Logf("送出全体 %d µs、うち待機 %d µs", report["writeUsMean"], report["paceUsMean"])

	// 実際の書き込み中に送信枠が回復すると待ち時間は0になる。
	if wait, ok := report["paceUsMean"]; !ok || wait < 0 || wait > report["writeUsMean"] {
		t.Fatal("送出待ちが送出時間の範囲外です", report)
	}
}
