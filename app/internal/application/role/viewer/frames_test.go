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
