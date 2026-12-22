package peer

import (
	"math"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
)

const delayURI = "http://www.webrtc.org/experiments/rtp-hdrext/playout-delay"

type delayFactory struct{}

func (delayFactory) NewInterceptor(string) (interceptor.Interceptor, error) {
	// 受信側の描画待ちが次の操作に加算されるため、最小・最大ともに0を要求する。
	delay, err := (rtp.PlayoutDelayExtension{}).Marshal()
	if err != nil {
		return nil, err
	}

	return &playout{delay: delay}, nil
}

type playout struct {
	interceptor.NoOp
	delay []byte
}

func (p *playout) BindLocalStream(info *interceptor.StreamInfo, writer interceptor.RTPWriter) interceptor.RTPWriter {
	for _, ext := range info.RTPHeaderExtensions {
		if ext.URI != delayURI || ext.ID <= 0 || ext.ID > math.MaxUint8 {
			continue
		}

		id := uint8(ext.ID)

		return interceptor.RTPWriterFunc(func(header *rtp.Header, payload []byte, attrs interceptor.Attributes) (int, error) {
			if err := header.SetExtension(id, p.delay); err != nil {
				return 0, err
			}

			return writer.Write(header, payload, attrs)
		})
	}

	return writer
}
