package host

import (
	"context"
	"testing"
	"time"

	"github.com/pion/rtp"
)

type stoppingWriter struct {
	cancel context.CancelFunc
	writes int
}

func (w *stoppingWriter) WriteRTP(*rtp.Packet) error {
	w.writes++
	w.cancel()

	return nil
}

func TestStopDuringBurst(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	writer := &stoppingWriter{cancel: cancel}
	ready := make(chan time.Time, 1)
	ready <- time.Now()
	stream := newTrack(writer)
	frames := output{sender: pacer{
		stream:  stream,
		wait:    ready,
		bps:     targetBPS,
		packets: []*rtp.Packet{{Payload: []byte{1}}, {Payload: []byte{2}}},
	}}
	defer frames.sender.stop()

	if reason := frames.awaitFrame(ctx, frameLoop{deadline: time.After(time.Second), ticks: nil, incoming: nil, handle: nil}); reason != end {
		t.Fatalf("共有停止を検出できませんでした %q", reason)
	}

	if writer.writes != 1 {
		t.Fatalf("先頭パケットで共有を停止したが %d 個送信", writer.writes)
	}
}
