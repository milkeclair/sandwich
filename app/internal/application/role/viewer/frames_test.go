package viewer

import (
	"bytes"
	"testing"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
)

func TestLargeFrame(t *testing.T) {
	builder := newBuilder(&codecs.VP8Packet{})
	frame := bytes.Repeat([]byte{0, 1}, 128*1024)
	sender := rtp.NewPacketizer(1200, 96, 1, &codecs.VP8Payloader{}, rtp.NewFixedSequencer(1), videoClock)
	for _, pkt := range sender.Packetize(frame, 4500) {
		builder.Push(pkt)
		if builder.Pop() != nil {
			t.Fatal("フレームが途中で分割された")
		}
	}
	builder.Push(sender.Packetize([]byte{0, 1}, 4500)[0])
	got := builder.Pop()
	if got == nil || !bytes.Equal(got.Data, frame) {
		t.Fatal("大きな画面を復元できない")
	}
}
