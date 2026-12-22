package host

import (
	"context"
	"testing"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"
)

type stoppingWriter struct {
	webrtc.TrackLocalContext
	webrtc.TrackLocalWriter
	codec  webrtc.RTPCodecCapability
	cancel context.CancelFunc
	writes int
}

func (w *stoppingWriter) CodecParameters() []webrtc.RTPCodecParameters {
	return []webrtc.RTPCodecParameters{{RTPCodecCapability: w.codec, PayloadType: 96}}
}
func (*stoppingWriter) SSRC() webrtc.SSRC                       { return 1 }
func (*stoppingWriter) SSRCRetransmission() webrtc.SSRC         { return 0 }
func (*stoppingWriter) SSRCForwardErrorCorrection() webrtc.SSRC { return 0 }
func (*stoppingWriter) ID() string                              { return "screen" }
func (w *stoppingWriter) WriteStream() webrtc.TrackLocalWriter  { return w }
func (w *stoppingWriter) WriteRTP(_ *rtp.Header, payload []byte) (int, error) {
	w.writes++
	w.cancel()
	return len(payload), nil
}

func TestStopDuringBurst(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	writer := &stoppingWriter{codec: webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: videoClock}, cancel: cancel}
	track, err := webrtc.NewTrackLocalStaticRTP(writer.codec, "video", "desktop")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = track.Bind(writer); err != nil {
		t.Fatal(err)
	}
	ready := make(chan time.Time, 1)
	ready <- time.Now()
	stream := newTrack(track)
	frames := output{sender: pacer{
		stream:  stream,
		wait:    ready,
		bps:     targetBPS,
		packets: []*rtp.Packet{{Payload: []byte{1}}, {Payload: []byte{2}}},
	}}
	defer frames.sender.stop()
	if reason := frames.awaitFrame(ctx, time.After(time.Second), nil, nil, nil); reason != end {
		t.Fatalf("共有停止を検出できませんでした %q", reason)
	}
	if writer.writes != 1 {
		t.Fatalf("先頭パケットで共有を停止したが %d 個送信", writer.writes)
	}
}
