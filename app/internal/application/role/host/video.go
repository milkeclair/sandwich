package host

import (
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"strconv"
	"time"
)

type source interface {
	snapshot(capture.Display) ([]byte, time.Duration)
	reset()
}
type video struct {
	source
	tracks   []*webrtc.TrackLocalStaticSample
	interval time.Duration
}

func attach(pc *webrtc.PeerConnection, count int) (*video, error) {
	capture, stream := newSource()
	v := &video{source: capture, interval: 100 * time.Millisecond}
	if !stream {
		return v, nil
	}
	v.interval = 50 * time.Millisecond
	// 遅れて届く切替前の映像を識別するため、モニターごとにトラックを分ける。
	for i := 0; i < count; i++ {
		track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeH264, ClockRate: 90000, SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f"}, "screen-"+strconv.Itoa(i), "desktop-"+strconv.Itoa(i))
		if err != nil {
			return nil, err
		}
		sender, err := pc.AddTrack(track)
		if err != nil {
			return nil, err
		}
		v.tracks = append(v.tracks, track)
		go drain(sender)
	}
	return v, nil
}

func drain(sender *webrtc.RTPSender) {
	for {
		if _, _, err := sender.ReadRTCP(); err != nil {
			return
		}
	}
}
func (v *video) write(index int, data []byte) error {
	return v.tracks[index].WriteSample(media.Sample{Data: data, Duration: v.interval})
}
