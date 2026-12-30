package viewer

import (
	"github.com/pion/rtp/codecs/av1/obu"
	"github.com/pion/rtp/codecs/vp9"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

// フレーム丸ごとの欠落は Pion の PrevDroppedPackets に現れない。
// 遅着で復元できたパケットを除くため、組み立て後の連番を比較する。
func (a *assembler) Pop() *media.Sample {
	for {
		sample := a.SampleBuilder.Pop()
		if sample == nil {
			return nil
		}

		headers := sample.RTPHeaders

		last := headers[len(headers)-1]
		// 先頭が差分画像なら連番が正常でも復号の基準がない。
		if !a.delivered || headers[0].SequenceNumber != a.expected || sample.PrevDroppedPackets != 0 {
			a.lost = true
		}

		a.expected = last.SequenceNumber + 1

		a.delivered = true
		if !last.Marker {
			a.lost = true
			continue
		}

		drop := a.lost && !a.keyframe(sample.Data)
		a.counts.record(drop, a.starts.take(sample.PacketTimestamp))

		if drop {
			continue
		}

		a.lost = false

		return sample
	}
}

func (a *assembler) keyframe(payload []byte) bool {
	if a.codec == webrtc.MimeTypeAV1 {
		header, err := obu.ParseOBUHeader(payload)

		return err == nil && header.Type == obu.OBUSequenceHeader
	}

	var h vp9.Header

	return h.Unmarshal(payload) == nil && h.Profile == 0 && !h.ShowExistingFrame && !h.NonKeyFrame
}
