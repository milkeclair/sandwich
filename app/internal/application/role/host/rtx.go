package host

import (
	"strconv"
	"strings"
	"sync"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"
)

// ReplaceTrack は最初の BindLocalStream で決めた再送形式を更新しない。
// 映像送出前に選んだ形式を、再送要求を処理する側にも渡す。
type repairs struct {
	interceptor.NoOp
	types sync.Map
}

func (r *repairs) NewInterceptor(string) (interceptor.Interceptor, error) { return r, nil }

func (r *repairs) BindLocalStream(info *interceptor.StreamInfo, next interceptor.RTPWriter) interceptor.RTPWriter {
	ssrc := info.SSRCRetransmission
	if ssrc == 0 || info.PayloadTypeRetransmission == 0 {
		return next
	}

	return interceptor.RTPWriterFunc(func(packet *rtp.Header, payload []byte, attrs interceptor.Attributes) (int, error) {
		if packet.SSRC == ssrc {
			if value, ok := r.types.Load(ssrc); ok {
				number, valid := value.(uint8)
				if !valid || number == 0 {
					return 0, nil
				}

				header := *packet
				header.PayloadType = number

				return next.Write(&header, payload, attrs)
			}
		}

		return next.Write(packet, payload, attrs)
	})
}

type replacement struct {
	webrtc.TrackLocal
	repairs *repairs
}

func (t replacement) Bind(ctx webrtc.TrackLocalContext) (webrtc.RTPCodecParameters, error) {
	codec, err := t.TrackLocal.Bind(ctx)
	if err == nil && ctx.SSRCRetransmission() != 0 {
		number := repairType(codec.PayloadType, ctx.CodecParameters())
		t.repairs.types.Store(uint32(ctx.SSRCRetransmission()), number)
	}

	return codec, err
}

func repairType(number webrtc.PayloadType, codecs []webrtc.RTPCodecParameters) uint8 {
	apt := "apt=" + strconv.Itoa(int(number))

	for _, codec := range codecs {
		if !strings.EqualFold(codec.MimeType, webrtc.MimeTypeRTX) {
			continue
		}

		for item := range strings.SplitSeq(codec.SDPFmtpLine, ";") {
			if strings.TrimSpace(item) == apt {
				return uint8(codec.PayloadType)
			}
		}
	}

	return 0
}
