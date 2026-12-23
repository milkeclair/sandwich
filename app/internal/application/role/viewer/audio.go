package viewer

import (
	"context"
	"encoding/base64"
	"math"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/media/opus"
	"github.com/pion/webrtc/v4"
)

func (call *stream) listenAudio(ctx context.Context, track *webrtc.TrackRemote) {
	if !strings.EqualFold(track.Codec().MimeType, webrtc.MimeTypeOpus) || !call.sound.CompareAndSwap(false, true) {
		return
	}

	dec := opus.NewDecoder()
	if dec == nil {
		return
	}

	defer dec.Close()
	play := call.playbackFunc(ctx, dec)
	var sequence audioSequence

	for ctx.Err() == nil {
		packet, _, err := track.ReadRTP()
		if err != nil {
			return
		}

		if len(packet.Payload) == 0 {
			continue
		}

		gap, ok := sequence.advance(packet.SequenceNumber)
		if !ok {
			continue
		}

		for range gap {
			play(nil)
		}

		play(packet.Payload)
	}
}

type audioSequence struct {
	next    uint16
	started bool
}

func (s *audioSequence) advance(number uint16) (uint16, bool) {
	var gap uint16
	if s.started {
		gap = number - s.next
		if gap > math.MaxInt16 {
			return 0, false
		}
	}

	s.next = number + 1
	s.started = true
	// 長い中断をまとめて補うと古い音声で再生待ちが埋まる。
	const limit = 3
	if gap > limit {
		return 0, true
	}

	return gap, true
}

func (call *stream) playbackFunc(ctx context.Context, dec *opus.Decoder) func([]byte) {
	return func(encodedAudio []byte) {
		if packet, ok := dec.Decode(encodedAudio); ok && ctx.Err() == nil {
			call.emit(event{Kind: "audio", Value: base64.StdEncoding.EncodeToString(packet[:])})
		}
	}
}
