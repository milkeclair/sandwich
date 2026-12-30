package viewer

import (
	"strings"

	"github.com/pion/webrtc/v4"
)

// WebCodecs が対応を確認したときだけ AV1 も回答に含める。
func restrictVideo(conn *webrtc.PeerConnection, av1 bool) error {
	for _, stream := range conn.GetTransceivers() {
		if stream.Kind() != webrtc.RTPCodecTypeVideo {
			continue
		}

		var allowed []webrtc.RTPCodecParameters

		for _, codec := range stream.Receiver().GetParameters().Codecs {
			if acceptedCodec(codec, av1) {
				allowed = append(allowed, codec)
			}
		}

		if len(allowed) == 0 {
			return webrtc.ErrCodecNotFound
		}

		if err := stream.SetCodecPreferences(allowed); err != nil {
			return err
		}
	}

	return nil
}

func acceptedCodec(codec webrtc.RTPCodecParameters, av1 bool) bool {
	if codec.MimeType == webrtc.MimeTypeAV1 && av1 && codec.ClockRate == videoClock {
		for item := range strings.SplitSeq(codec.SDPFmtpLine, ";") {
			key, value, _ := strings.Cut(strings.TrimSpace(item), "=")
			if strings.EqualFold(key, "profile") && value != "0" {
				return false
			}
		}

		return true
	}

	return codec.MimeType == webrtc.MimeTypeVP9 && codec.SDPFmtpLine == "profile-id=0"
}
