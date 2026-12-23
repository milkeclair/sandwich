package viewer

import (
	"bytes"
	"testing"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
)

func TestRefreshInFlight(t *testing.T) {
	builder := newBuilder(0)
	sender := rtp.NewPacketizer(1200, 96, 1, &codecs.VP9Payloader{}, rtp.NewFixedSequencer(1), videoClock)
	delta := []byte{0x86, 1}
	builder.Push(sender.Packetize(delta, 3000)[0])
	builder.Flush()
	builder.Pop()

	key := append([]byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}, bytes.Repeat([]byte{1}, 700000)...)
	requested := time.Now().Add(-refreshInterval)

	for _, part := range sender.Packetize(key, 3000) {
		builder.Push(part)
		builder.Pop()

		if builder.needsRefresh(part, requested) {
			t.Fatal("復旧用の画像を受信中に次の画像を要求しました")
		}
	}
}

func TestRefreshAfterLoss(t *testing.T) {
	builder := newBuilder(0)
	builder.lost = true

	next := packet(packetTime{seq: 5, stamp: 9000}, 0x4c, 0x86)
	if !builder.needsRefresh(next, time.Now().Add(-refreshInterval)) {
		t.Fatal("差分画像が続いても復旧を再要求できません")
	}
}

func TestRefreshInterval(t *testing.T) {
	builder := newBuilder(0)
	builder.lost = true

	next := packet(packetTime{seq: 6, stamp: 12000}, 0x4c, 0x86)
	if builder.needsRefresh(next, time.Now()) {
		t.Fatal("直前に送信した復旧要求を繰り返しました")
	}
}
