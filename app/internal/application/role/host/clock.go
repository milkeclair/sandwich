package host

import (
	"time"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
)

const mtu = 1200

type packetWriter interface{ WriteRTP(*rtp.Packet) error }

type videoTrack struct {
	track   packetWriter
	packets rtp.Packetizer
	start   time.Time
	ticks   uint64
}

func newTrack(track packetWriter) *videoTrack {
	return &videoTrack{track: track, packets: rtp.NewPacketizerWithOptions(mtu, &codecs.VP9Payloader{}, rtp.NewRandomSequencer(), videoClock)}
}

func (v *videoTrack) split(encoded []byte, at time.Time) []*rtp.Packet {
	if v.start.IsZero() {
		v.start = at
	} else {
		// 毎回差分を丸めると誤差が蓄積する。長時間でも積が溢れないよう秒と端数を分ける。
		span := uint64(max(at.Sub(v.start), 0))
		const second = uint64(time.Second)
		ticks := span/second*videoClock + span%second*videoClock/second
		ticks = max(ticks, v.ticks+1)
		const mask = 1<<32 - 1
		v.packets.SkipSamples(uint32((ticks - v.ticks) & mask))
		v.ticks = ticks
	}

	return v.packets.Packetize(encoded, 0)
}
