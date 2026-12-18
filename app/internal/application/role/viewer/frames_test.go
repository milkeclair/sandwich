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
	builder := newBuilder()
	frame := append([]byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}, bytes.Repeat([]byte{0, 1}, 128*1024)...)
	sender := rtp.NewPacketizer(1200, 96, 1, &codecs.VP9Payloader{}, rtp.NewFixedSequencer(1), videoClock)
	for _, pkt := range sender.Packetize(frame, 4500) {
		builder.Push(pkt)
		if builder.Pop() != nil {
			t.Fatal("フレームが途中で分割された")
		}
	}
	builder.Push(sender.Packetize([]byte{0x86, 1}, 4500)[0])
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
	builder := newBuilder()
	builder.Push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 65535, Marker: true}, Payload: []byte{0x0c, 1}})
	builder.Push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 0, Timestamp: 18000, Marker: true}, Payload: []byte{0x0c, 2}})
	builder.Pop()
	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, []byte{2}) {
		t.Fatal("連番の周回後に次の画像を待っている")
	}
}

func TestReorderedFrame(t *testing.T) {
	builder := newBuilder()
	builder.Push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 1, Marker: true}, Payload: []byte{0x0c, 1}})
	builder.Push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 2, Timestamp: 18000}, Payload: []byte{0x08, 2}})
	builder.Pop()
	builder.Push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 4, Timestamp: 18000, Marker: true}, Payload: []byte{4, 4}})
	builder.Push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 3, Timestamp: 18000}, Payload: []byte{0, 3}})
	builder.Push(&rtp.Packet{Header: rtp.Header{SequenceNumber: 5, Timestamp: 21000, Marker: true}, Payload: []byte{0x0c, 5}})
	frame := builder.Pop()
	if frame == nil || !bytes.Equal(frame.Data, []byte{2, 3, 4}) {
		t.Fatal("遅れたパケットを復元できない")
	}
}
