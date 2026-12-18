package host

import (
	"strconv"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

type source interface {
	snapshot(capture.Display, int) ([]byte, time.Duration)
	reset()
}
type video struct {
	source
	codec    string
	tracks   []*webrtc.TrackLocalStaticSample
	interval time.Duration
	fps      int
}

const (
	stillInterval = 100 * time.Millisecond
	normalFPS     = 30
	fastFPS       = 60
	videoClock    = 90000
)

func attach(conn *webrtc.PeerConnection, count int) (*video, error) {
	capture, codec := newSource()
	senderVideo := &video{source: capture, codec: codec, interval: stillInterval}
	if codec == "" {
		return senderVideo, nil
	}
	senderVideo.setRate(normalFPS)
	capability := webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeH264, ClockRate: videoClock, SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f"}
	if codec == "VP8" {
		capability = webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8, ClockRate: videoClock}
	}
	// 遅れて届く切替前の映像を識別するため、モニターごとにトラックを分ける。
	for i := 0; i < count; i++ {
		track, err := webrtc.NewTrackLocalStaticSample(capability, "screen-"+strconv.Itoa(i), "desktop-"+strconv.Itoa(i))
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

func (v *video) setRate(fps int) bool {
	if fps != normalFPS && fps != fastFPS || fps == v.fps || v.codec == "" {
		return false
	}
	v.fps = fps
	v.interval = time.Second / time.Duration(fps)
	return true
}
