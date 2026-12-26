package viewer

import (
	"bytes"
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
)

func TestLargeFrame(t *testing.T) {
	builder := newBuilder(0)
	frame := append([]byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}, bytes.Repeat([]byte{0, 1}, 128*1024)...)

	sender := rtp.NewPacketizer(1200, 96, 1, &codecs.VP9Payloader{}, rtp.NewFixedSequencer(1), videoClock)
	for _, pkt := range sender.Packetize(frame, 4500) {
		builder.Push(pkt)

		if !pkt.Marker && builder.Pop() != nil {
			t.Fatal("フレームが途中で分割された")
		}
	}

	got := builder.Pop()
	if got == nil || !bytes.Equal(got.Data, frame) {
		t.Fatal("大きな画面を復元できない")
	}
}

func TestResumeDrawing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		call := &stream{queued: make(chan struct{}, 1)}
		call.queued <- struct{}{}
		go func() {
			time.Sleep(600 * time.Millisecond)
			<-call.queued
		}()

		if !call.reserve(t.Context()) {
			t.Fatal("描画が再開しても映像を送れない")
		}
	})
}

func TestDrawingTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		call := &stream{queued: make(chan struct{}, 1)}
		call.queued <- struct{}{}

		if call.reserve(t.Context()) {
			t.Fatal("未処理の上限を超えた")
		}
	})
}

func TestCancelDrawing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		call := &stream{queued: make(chan struct{}, 1)}
		call.queued <- struct{}{}
		done := make(chan bool, 1)
		go func() { done <- call.reserve(ctx) }()
		synctest.Wait()
		cancel()
		synctest.Wait()

		select {
		case <-done:
		default:
			t.Fatal("切断後も描画を待っている")
		}
	})
}

func TestImmediateFrame(t *testing.T) {
	builder := newBuilder(0)
	builder.Push(&rtp.Packet{SequenceNumber: 65535, Marker: true, Payload: []byte{0x0c, 0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}})
	builder.Push(&rtp.Packet{SequenceNumber: 0, Timestamp: 18000, Marker: true, Payload: []byte{0x0c, 2}})
	builder.Pop()

	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, []byte{2}) {
		t.Fatal("連番の周回後に次の画像を待っている")
	}
}

func TestReorderedFrame(t *testing.T) {
	builder := newBuilder(0)
	builder.Push(&rtp.Packet{SequenceNumber: 1, Marker: true, Payload: []byte{0x0c, 0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}})
	builder.Push(&rtp.Packet{SequenceNumber: 2, Timestamp: 18000, Payload: []byte{0x08, 2}})
	builder.Pop()
	builder.Push(&rtp.Packet{SequenceNumber: 4, Timestamp: 18000, Marker: true, Payload: []byte{4, 4}})
	builder.Push(&rtp.Packet{SequenceNumber: 3, Timestamp: 18000, Payload: []byte{0, 3}})
	builder.Push(&rtp.Packet{SequenceNumber: 5, Timestamp: 21000, Marker: true, Payload: []byte{0x0c, 5}})

	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, []byte{2, 3, 4}) {
		t.Fatal("遅れたパケットを復元できない")
	}
}

func TestInitialGap(t *testing.T) {
	builder := newBuilder(0)
	head := packet(packetTime{seq: 1}, 0x08, 0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0)
	head.Marker = false
	builder.Push(head)
	builder.Push(packet(packetTime{seq: 3}, 0x04, 3))

	if builder.Pop() != nil {
		t.Fatal("欠けた最初の画像が届きました")
	}

	middle := packet(packetTime{seq: 2}, 0, 2)
	middle.Marker = false
	builder.Push(middle)
	builder.Push(packet(packetTime{seq: 4, stamp: 3000}, 0x4c, 0x86))

	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0, 2, 3}) {
		t.Fatal("途中で遅れたパケットを復元できません")
	}
}
