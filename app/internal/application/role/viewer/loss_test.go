package viewer

import (
	"bytes"
	"testing"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
)

func packet(seq uint16, stamp uint32, data ...byte) *rtp.Packet {
	return &rtp.Packet{Header: rtp.Header{Version: 2, SequenceNumber: seq, Timestamp: stamp, Marker: true}, Payload: data}
}

func TestLostVP8(t *testing.T) {
	builder := newBuilder(&codecs.VP8Packet{})
	builder.Push(packet(1, 0, 0x10, 0))
	builder.Push(packet(2, 18000, 0x10, 1))
	builder.Pop()
	builder.Pop()
	builder.Push(packet(4, 24000, 0x10, 3))
	builder.Push(packet(5, 27000, 0x10, 5))
	builder.Push(packet(6, 30000, 0x10, 6))
	builder.Push(packet(7, 33000, 0x10, 7))
	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, []byte{6}) {
		t.Fatalf("欠落後のVP8の再開位置が不正: %v", frame)
	}
}

func TestLostAVC(t *testing.T) {
	builder := newBuilder(&codecs.H264Packet{IsAVC: true})
	builder.Push(packet(10, 0, 0x65, 0))
	builder.Push(packet(11, 18000, 0x41, 1))
	builder.Pop()
	builder.Pop()
	builder.Push(packet(13, 24000, 0x41, 5))
	builder.Push(packet(14, 27000, 0x65, 6))
	builder.Push(packet(15, 30000, 0x41, 7))
	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, []byte{0, 0, 0, 2, 0x65, 6}) {
		t.Fatalf("欠落後のH.264の再開位置が不正: %v", frame)
	}
}

func TestMissingMarker(t *testing.T) {
	builder := newBuilder(&codecs.VP8Packet{})
	head := packet(1, 0, 0x10, 0)
	head.Marker = false
	builder.Push(head)
	builder.Push(packet(2, 18000, 0x10, 2))
	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, []byte{2}) {
		t.Fatalf("末尾のない画像を渡した: %v", frame)
	}
}

func TestLostVP9(t *testing.T) {
	builder := newBuilder(&codecs.VP9Packet{})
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
