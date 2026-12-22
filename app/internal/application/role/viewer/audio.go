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
	play := func(encodedAudio []byte) {
		if packet, ok := dec.Decode(encodedAudio); ok && ctx.Err() == nil {
			call.emit(event{Kind: "audio", Value: base64.StdEncoding.EncodeToString(packet[:])})
		}
	}
	var next uint16
	started := false

	for ctx.Err() == nil {
		packet, _, err := track.ReadRTP()
		if err != nil {
			return
		}

		if len(packet.Payload) == 0 {
			continue
		}

		if started {
			gap := packet.SequenceNumber - next
			if gap > math.MaxInt16 {
				continue
			}

			// 長い中断をまとめて補うと古い音声で再生待ちが埋まる。
			const limit = 3
			if gap <= limit {
				for range gap {
					play(nil)
				}
			}
		}

		next = packet.SequenceNumber + 1
		started = true
		play(packet.Payload)
	}
}
