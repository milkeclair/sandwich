package viewer

import (
	"context"
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media/samplebuilder"
)

const (
	videoClock = 90000
	maxScreens = 64
	maxLate    = 16384
	maxDelay   = 150 * time.Millisecond
	maxFrame   = 1 << 24
	maxPending = 8
)

func (call *stream) read(ctx context.Context, track *webrtc.TrackRemote) {
	name, ok := strings.CutPrefix(track.StreamID(), "desktop-")
	index, err := strconv.Atoi(name)
	if !ok || err != nil || index < 0 || index >= maxScreens {
		call.end()
		return
	}
	var decoder rtp.Depacketizer
	mime := track.Codec().MimeType
	switch mime {
	case webrtc.MimeTypeVP8:
		decoder = &codecs.VP8Packet{}
	case webrtc.MimeTypeH264:
		decoder = &codecs.H264Packet{}
	default:
		call.end()
		return
	}
	builder := newBuilder(decoder)
	for {
		pkt, _, err := track.ReadRTP()
		if err != nil {
			return
		}
		builder.Push(pkt)
		for sample := builder.Pop(); sample != nil; sample = builder.Pop() {
			if !call.frame(ctx, index, mime, sample.Data) {
				call.end()
				return
			}
		}
	}
}

func (call *stream) frame(ctx context.Context, index int, mime string, data []byte) bool {
	if len(data) == 0 || len(data) > maxFrame {
		return false
	}
	if !call.reserve(ctx) {
		return false
	}
	call.emit(event{Kind: "frame", Screen: index, Codec: mime, Value: base64.StdEncoding.EncodeToString(data)})
	return true
}

// 1枚で数百パケットになるため、遅延の上限をパケット数だけで決めない。
func newBuilder(decoder rtp.Depacketizer) *samplebuilder.SampleBuilder {
	return samplebuilder.New(maxLate, decoder, videoClock, samplebuilder.WithMaxTimeDelay(maxDelay))
}

// 復号前の差分フレームを捨てると、次のキーフレームまで画面が崩れる。
func (call *stream) reserve(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case call.queued <- struct{}{}:
		return true
	default:
	}
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case call.queued <- struct{}{}:
		return ctx.Err() == nil
	case <-ctx.Done():
		return false
	case <-timer.C:
		return false
	}
}
