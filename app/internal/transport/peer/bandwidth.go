package peer

import (
	"sync/atomic"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/cc"
	"github.com/pion/interceptor/pkg/gcc"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
)

const (
	initialBPS = 4_000_000
	minBPS     = 500_000
	maxBPS     = 50_000_000
)

// Bandwidth は実際に到着通知が届いた接続だけで推定値を利用する。
type Bandwidth struct {
	estimator *gcc.SendSideBWE
	received  atomic.Int64
	path      atomic.Pointer[Route]
}

// Target は未対応の受信側では従来の4Mbpsを維持する。
func (b *Bandwidth) Target() int {
	if b == nil {
		return initialBPS
	}

	last := b.received.Load()
	if last == 0 {
		return initialBPS
	}

	const maxAge = 3 * time.Second
	target := min(maxBPS, max(minBPS, b.estimator.GetTargetBitrate()))

	// 受信通知が途切れたときに以前の高い推定を使い続けない。
	if time.Since(time.UnixMilli(last)) > maxAge {
		return min(initialBPS, target)
	}

	return target
}

type feedback struct {
	*gcc.SendSideBWE
	link *Bandwidth
}

func (f feedback) WriteRTCP(packets []rtcp.Packet, attributes interceptor.Attributes) error {
	if err := f.SendSideBWE.WriteRTCP(packets, attributes); err != nil {
		return err
	}

	for _, packet := range packets {
		if report, ok := packet.(*rtcp.TransportLayerCC); ok && len(report.RecvDeltas) > 0 {
			f.link.received.Store(time.Now().UnixMilli())
			break
		}
	}

	return nil
}

func (b *Bandwidth) install(engine *webrtc.MediaEngine, registry *interceptor.Registry) error {
	factory, err := cc.NewInterceptor(func() (cc.BandwidthEstimator, error) {
		// 映像だけを送信ループで分散する。二重に待たせると音声も映像の後ろに並ぶ。
		estimator, err := gcc.NewSendSideBWE(gcc.SendSideBWEInitialBitrate(initialBPS),
			gcc.SendSideBWEMinBitrate(minBPS), gcc.SendSideBWEMaxBitrate(maxBPS),
			gcc.SendSideBWEPacer(gcc.NewNoOpPacer()))
		if err != nil {
			return nil, err
		}

		b.estimator = estimator

		return feedback{estimator, b}, nil
	})
	if err != nil {
		return err
	}

	registry.Add(factory)

	return webrtc.ConfigureTWCCHeaderExtensionSender(engine, registry)
}
