package viewer

import (
	"encoding/binary"

	"github.com/pion/rtp/codecs"
	"github.com/pion/rtp/codecs/vp9"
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
		if a.delivered && headers[0].SequenceNumber != a.expected || sample.PrevDroppedPackets != 0 {
			a.lost = true
		}
		a.expected = last.SequenceNumber + 1
		a.delivered = true
		if !last.Marker {
			a.lost = true
			continue
		}
		if a.lost && !a.keyframe(sample.Data) {
			continue
		}
		a.lost = false
		return sample
	}
}

func (a *assembler) keyframe(data []byte) bool {
	switch a.decoder.(type) {
	case *codecs.VP9Packet:
		var h vp9.Header
		return h.Unmarshal(data) == nil && h.Profile == 0 && !h.ShowExistingFrame && !h.NonKeyFrame
	case *codecs.VP8Packet:
		return len(data) > 0 && data[0]&1 == 0
	}
	const (
		prefix   = 4
		typeMask = 31
		idr      = 5
	)
	for len(data) >= prefix {
		size := int(binary.BigEndian.Uint32(data))
		data = data[prefix:]
		if size <= 0 || size > len(data) {
			return false
		}
		if data[0]&typeMask == idr {
			return true
		}
		data = data[size:]
	}
	return false
}
