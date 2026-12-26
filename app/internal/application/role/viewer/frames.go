package viewer

import (
	"context"
	"encoding/base64"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/pion/rtcp"
	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media/samplebuilder"
)

const (
	videoClock      = 90000
	maxScreens      = 64
	maxLate         = 16384
	maxDelay        = 150 * time.Millisecond
	maxFrame        = 1 << 24
	maxPending      = 8
	refreshInterval = 500 * time.Millisecond
	predicted       = 0x40
	beginning       = 0x08
)

func screenIndex(track *webrtc.TrackRemote) (int, bool) {
	name, ok := strings.CutPrefix(track.StreamID(), "desktop-")
	index, err := strconv.Atoi(name)

	return index, ok && err == nil && index >= 0 && index < maxScreens
}

func (call *stream) read(ctx context.Context, track *webrtc.TrackRemote) {
	index, ok := screenIndex(track)
	if !ok || track.Codec().MimeType != webrtc.MimeTypeVP9 {
		call.end()

		return
	}

	builder := newBuilder(track.SSRC())
	call.frames[index].Store(builder.counts)

	for {
		pkt, _, err := track.ReadRTP()
		if err != nil {
			return
		}

		builder.Push(pkt)

		if !call.drain(ctx, index, builder) {
			call.end()

			return
		}

		if builder.needsRefresh(pkt) && !call.refresh(index) {
			call.end()

			return
		}
	}
}

func (call *stream) refresh(index int) bool {
	if index < 0 || index >= len(call.frames) {
		return true
	}

	track := call.frames[index].Load()
	if track == nil || !track.reserveRefresh(time.Now()) {
		return true
	}

	loss := &rtcp.PictureLossIndication{MediaSSRC: uint32(track.ssrc)}

	return call.peer.WriteRTCP([]rtcp.Packet{loss}) == nil
}

func (call *stream) frame(ctx context.Context, index int, encoded []byte) bool {
	if len(encoded) == 0 || len(encoded) > maxFrame {
		return false
	}

	if !call.reserve(ctx) {
		return false
	}

	call.emit(event{Kind: "frame", Screen: index, Codec: webrtc.MimeTypeVP9, Value: base64.StdEncoding.EncodeToString(encoded)})

	return true
}

// 1枚で数百パケットになるため、遅延の上限をパケット数だけで決めない。
func newBuilder(ssrc webrtc.SSRC) *assembler {
	return &assembler{
		counts:        &videoTrack{ssrc: ssrc},
		SampleBuilder: samplebuilder.New(maxLate, &codecs.VP9Packet{}, videoClock, samplebuilder.WithMaxTimeDelay(maxDelay), samplebuilder.WithRTPHeaders(true)),
	}
}

type delivery struct {
	delivered bool
	expected  uint16
	lost      bool
}

type arrival struct {
	next    uint16
	started bool
	gap     uint32
	waiting bool
}

type assembler struct {
	counts *videoTrack
	starts arrivals
	delivery
	arrival
	*samplebuilder.SampleBuilder
}

func (a *assembler) Push(pkt *rtp.Packet) {
	a.starts.observe(pkt.Timestamp)
	a.SampleBuilder.Push(pkt)
	// 途中からの受信や欠落がある間は、遅着パケットを待つ余地を残す。
	if !a.started || pkt.SequenceNumber != a.next {
		// 最初から独立画像の先頭を受け取った場合は、次の画像を待つ必要がない。
		a.waiting = a.started || len(pkt.Payload) == 0 || pkt.Payload[0]&(beginning|predicted) != beginning
		a.started = true
		a.gap = pkt.Timestamp
	}

	a.next = pkt.SequenceNumber + 1
	if !pkt.Marker {
		return
	}

	if a.waiting {
		const window = videoClock * maxDelay / time.Second
		// RTP時刻は32ビットで周回する。半周以上の差は遅着として扱う。
		elapsed := pkt.Timestamp - a.gap
		if elapsed > math.MaxInt32 || elapsed <= uint32(window) {
			return
		}

		a.waiting = false
	}

	// WebCodecsには受信時刻を渡すため、次の画像から再生時間を算出する必要がない。
	a.Flush()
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

func (call *stream) drain(ctx context.Context, index int, builder *assembler) bool {
	for sample := builder.Pop(); sample != nil; sample = builder.Pop() {
		if !call.frame(ctx, index, sample.Data) {
			return false
		}
	}

	return true
}

func (a *assembler) needsRefresh(pkt *rtp.Packet) bool {
	// Pionは差分画像の全パケットにVP9のPビットを立てる。復旧用の画像は
	// 受信だけで再要求間隔を超えることがあるため、差分が届くまで待つ。
	return a.lost && len(pkt.Payload) > 0 && pkt.Payload[0]&predicted != 0
}
