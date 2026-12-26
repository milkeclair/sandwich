package viewer

import (
	"bytes"
	"testing"

	"github.com/pion/rtp"
)

type packetTime struct {
	seq   uint16
	stamp uint32
}

func packet(at packetTime, payload ...byte) *rtp.Packet {
	return &rtp.Packet{Version: 2, SequenceNumber: at.seq, Timestamp: at.stamp, Marker: true, Payload: payload}
}

func TestMissingMarker(t *testing.T) {
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	builder := newBuilder(0)
	head := packet(packetTime{seq: 1, stamp: 0}, 0x08, 0x86)
	head.Marker = false
	builder.Push(head)
	builder.Push(packet(packetTime{seq: 2, stamp: 18000}, append([]byte{0x0c}, key...)...))

	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, key) {
		t.Fatalf("末尾のない画像を渡した: %v", frame)
	}
}

func TestLostVP9(t *testing.T) {
	builder := newBuilder(0)
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	builder.Push(packet(packetTime{seq: 1, stamp: 0}, append([]byte{0x0c}, key...)...))
	builder.Push(packet(packetTime{seq: 2, stamp: 18000}, 0x4c, 0x86))
	builder.Pop()
	builder.Pop()
	builder.Push(packet(packetTime{seq: 4, stamp: 24000}, 0x4c, 0x86))
	builder.Push(packet(packetTime{seq: 5, stamp: 27000}, 0x4c, 0x88))
	builder.Push(packet(packetTime{seq: 6, stamp: 30000}, append([]byte{0x0c}, key...)...))
	builder.Push(packet(packetTime{seq: 7, stamp: 33000}, 0x4c, 0x86))

	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, key) {
		t.Fatal("欠落後にVP9のキーフレームから再開できません")
	}
}

func TestDroppedFrames(t *testing.T) {
	builder := newBuilder(0)
	builder.Push(packet(packetTime{seq: 1, stamp: 0}, 0x0c, 0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0))
	builder.Push(packet(packetTime{seq: 2, stamp: 18000}, 0x4c, 0x86))
	builder.Pop()
	builder.Pop()

	// 連番の飛びはパケット単位なので、復旧待ちで捨てた差分映像のみを数える。
	builder.Push(packet(packetTime{seq: 6, stamp: 24000}, 0x4c, 0x86))
	builder.Push(packet(packetTime{seq: 7, stamp: 27000}, 0x4c, 0x88))
	builder.Flush()
	builder.Pop()

	if _, dropped := builder.counts.totals(); dropped != 2 {
		t.Fatalf("復旧待ちで破棄した枚数 = %d", dropped)
	}
}

func TestPartialFrame(t *testing.T) {
	builder := newBuilder(0)
	head := packet(packetTime{seq: 1, stamp: 0}, 0x08, 0x86)
	head.Marker = false
	builder.Push(head)
	builder.Push(packet(packetTime{seq: 2, stamp: 18000}, 0x0c, 0x86))
	builder.Pop()

	if received, _ := builder.counts.totals(); received != 1 {
		t.Fatalf("末尾まで届いた枚数 = %d", received)
	}
}

func TestInitialDelta(t *testing.T) {
	builder := newBuilder(0)
	builder.Push(packet(packetTime{seq: 2, stamp: 3000}, 0x4c, 0x86))
	builder.Flush()

	if builder.Pop() != nil {
		t.Fatal("基準画像が届く前に差分画像を渡しました")
	}
}

func TestFirstKeyframe(t *testing.T) {
	builder := newBuilder(0)
	builder.Push(packet(packetTime{seq: 2, stamp: 3000}, 0x4c, 0x86))
	builder.Push(packet(packetTime{seq: 3, stamp: 6000}, 0x4c, 0x86))
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	builder.Push(packet(packetTime{seq: 4, stamp: 9000}, append([]byte{0x0c}, key...)...))
	builder.Flush()

	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, key) || builder.lost {
		t.Fatal("最初のキーフレームから復号を再開できません")
	}
}

func (c *videoTrack) totals() (uint64, uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.received, c.dropped
}
