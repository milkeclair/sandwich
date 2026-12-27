package viewer

import (
	"github.com/pion/webrtc/v4"
)

// Linux の WebCodecs にはVP9用の復旧・フレーム解析を経由して渡す。
func restrictVideo(conn *webrtc.PeerConnection) error {
	for _, stream := range conn.GetTransceivers() {
		if stream.Kind() != webrtc.RTPCodecTypeVideo {
			continue
		}

		var allowed []webrtc.RTPCodecParameters

		for _, codec := range stream.Receiver().GetParameters().Codecs {
			if codec.MimeType == webrtc.MimeTypeVP9 && codec.SDPFmtpLine == "profile-id=0" {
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
