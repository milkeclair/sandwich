package viewer

import (
	"bytes"
	"testing"

	"github.com/pion/rtp"
)

func packet(seq uint16, stamp uint32, data ...byte) *rtp.Packet {
	return &rtp.Packet{Header: rtp.Header{Version: 2, SequenceNumber: seq, Timestamp: stamp, Marker: true}, Payload: data}
}

func TestMissingMarker(t *testing.T) {
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	builder := newBuilder()
	head := packet(1, 0, 0x08, 0x86)
	head.Marker = false
	builder.Push(head)
	builder.Push(packet(2, 18000, append([]byte{0x0c}, key...)...))
	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, key) {
		t.Fatalf("末尾のない画像を渡した: %v", frame)
	}
}

func TestLostVP9(t *testing.T) {
	builder := newBuilder()
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	builder.Push(packet(1, 0, append([]byte{0x0c}, key...)...))
	builder.Push(packet(2, 18000, 0x4c, 0x86))
	builder.Pop()
	builder.Pop()
	builder.Push(packet(4, 24000, 0x4c, 0x86))
	builder.Push(packet(5, 27000, 0x4c, 0x88))
	builder.Push(packet(6, 30000, append([]byte{0x0c}, key...)...))
	builder.Push(packet(7, 33000, 0x4c, 0x86))
	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, key) {
		t.Fatal("欠落後にVP9のキーフレームから再開できません")
	}
}
