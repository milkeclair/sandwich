package viewer

import (
	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media/samplebuilder"
)

func trackBuilder(track *webrtc.TrackRemote) *assembler {
	if track.Codec().MimeType == webrtc.MimeTypeAV1 {
		return assemble(track.SSRC(), webrtc.MimeTypeAV1)
	}

	return newBuilder(track.SSRC())
}

func newBuilder(ssrc webrtc.SSRC) *assembler { return assemble(ssrc, webrtc.MimeTypeVP9) }

// 1枚で数百パケットになるため、遅延の上限をパケット数だけで決めない。
func assemble(ssrc webrtc.SSRC, codec string) *assembler {
	var decoder rtp.Depacketizer = &codecs.VP9Packet{}
	if codec == webrtc.MimeTypeAV1 {
		decoder = &codecs.AV1Depacketizer{}
	}

	return &assembler{
		codec: codec, counts: &videoTrack{ssrc: ssrc},
		SampleBuilder: samplebuilder.New(maxLate, decoder, videoClock, samplebuilder.WithMaxTimeDelay(maxDelay), samplebuilder.WithRTPHeaders(true)),
	}
}

const sequenceStart = 0x08

func (a *assembler) independent(payload []byte) bool {
	if len(payload) == 0 {
		return false
	}

	if a.codec == webrtc.MimeTypeAV1 {
		return payload[0]&sequenceStart != 0
	}

	return payload[0]&(beginning|predicted) == beginning
}

func (a *assembler) dependent(payload []byte) bool {
	if len(payload) == 0 {
		return false
	}

	if a.codec == webrtc.MimeTypeAV1 {
		return payload[0]&sequenceStart == 0
	}

	return payload[0]&predicted != 0
}
