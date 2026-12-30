package host

import (
	"strings"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v4"
)

const av1Codec = "AV1"

// 操作側が映像の全トラックでAV1を受理したときだけ、最初の送出前に切り替える。
func (v *video) acceptsAV1() bool {
	if len(v.senders) == 0 {
		return false
	}

	for _, sender := range v.senders {
		if !mainProfile(sender.GetParameters().Codecs) {
			return false
		}
	}

	return true
}

func mainProfile(available []webrtc.RTPCodecParameters) bool {
	for _, codec := range available {
		if !strings.EqualFold(codec.MimeType, webrtc.MimeTypeAV1) || codec.ClockRate != videoClock {
			continue
		}

		supported := true

		for item := range strings.SplitSeq(codec.SDPFmtpLine, ";") {
			name, value, _ := strings.Cut(strings.TrimSpace(item), "=")
			if strings.EqualFold(name, "profile") && value != "0" {
				supported = false
			}
		}

		if supported {
			return true
		}
	}

	return false
}

func (v *video) useAV1(src source) error {
	capability := webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeAV1, ClockRate: videoClock}

	for index, sender := range v.senders {
		old := sender.Track()

		track, err := webrtc.NewTrackLocalStaticRTP(capability, old.ID(), old.StreamID())
		if err != nil {
			return err
		}

		if err := sender.ReplaceTrack(replacement{track, v.repairs}); err != nil {
			return err
		}

		v.tracks[index] = &videoTrack{track: track, packets: rtp.NewPacketizerWithOptions(mtu, &codecs.AV1Payloader{}, rtp.NewRandomSequencer(), videoClock)}
	}

	v.reset()
	v.source = src
	v.codec = av1Codec

	return nil
}

func (v *video) selectEncoder(screens capture.Layout) error {
	if !v.acceptsAV1() {
		return nil
	}

	encoder := hardwareSource(screens)
	if portal, ok := v.source.(interface{ accelerate(capture.Layout) source }); ok {
		encoder = portal.accelerate(screens)
	}

	if encoder == nil {
		return nil
	}

	if err := v.useAV1(encoder); err != nil {
		encoder.reset()

		return err
	}

	return nil
}
