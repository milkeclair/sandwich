//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"testing"
	"time"

	"github.com/pion/rtcp"
)

func TestFullIntraRequest(t *testing.T) {
	stream, receiver := videoLoop(t)
	sender := pacer{bps: targetBPS}
	defer sender.stop()
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	sender.writeFrame(t, videoFrame{stream: stream.tracks[0], encoded: key, captured: time.Now()})
	readFrame(t, receiver.received)

	track := receiver.conn.GetReceivers()[0].Track()
	if track == nil {
		t.Fatal("映像トラックを取得できません")
	}

	// 映像の復号に必要な参照フレームを失った受信側からの要求を再現する。
	report := &rtcp.FullIntraRequest{FIR: []rtcp.FIREntry{{SSRC: uint32(track.SSRC()), SequenceNumber: 1}}}
	if err := receiver.conn.WriteRTCP([]rtcp.Packet{report}); err != nil {
		t.Fatal(err)
	}

	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for !stream.requests[0].Load() {
		select {
		case <-ticker.C:
		case <-timeout.C:
			t.Fatal("FIRが送信側の復旧要求に反映されない")
		}
	}
}
