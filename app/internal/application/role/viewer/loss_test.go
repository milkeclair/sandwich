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
	builder := newBuilder()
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
	builder := newBuilder()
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
