package host

import (
	"strconv"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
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

const (
	stillInterval = 100 * time.Millisecond
	frameInterval = 50 * time.Millisecond
	videoClock    = 90000
)

func attach(conn *webrtc.PeerConnection, count int) (*video, error) {
	capture, stream := newSource()
	senderVideo := &video{source: capture, interval: stillInterval}
	if !stream {
		return senderVideo, nil
	}
	senderVideo.interval = frameInterval
	// 遅れて届く切替前の映像を識別するため、モニターごとにトラックを分ける。
	for i := 0; i < count; i++ {
		track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeH264, ClockRate: videoClock, SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f"}, "screen-"+strconv.Itoa(i), "desktop-"+strconv.Itoa(i))
		if err != nil {
			return nil, err
		}
		sender, err := conn.AddTrack(track)
		if err != nil {
			return nil, err
		}
		senderVideo.tracks = append(senderVideo.tracks, track)
		go drain(sender)
	}
	return senderVideo, nil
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
