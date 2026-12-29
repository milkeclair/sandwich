package host

import (
	"strconv"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
)

type captureOptions struct {
	fps, bps int
	size     *resolution
	measured *timings
}

type source interface {
	snapshot(capture.Display, captureOptions) ([]byte, time.Duration)
	reset()
	keyframe()
}
type refreshRate struct {
	refreshed time.Time
	interval  time.Duration
	fps       int
}

type encodings struct {
	repairs  *repairs
	senders  []*webrtc.RTPSender
	tracks   []*videoTrack
	requests []atomic.Bool
	losses   []atomic.Bool
	codec    string
}

type video struct {
	preview preview
	refreshRate
	encodings
	rate bitrate
	source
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
	senderVideo.losses = make([]atomic.Bool, count)
	senderVideo.requests = make([]atomic.Bool, count)
	capability := webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: videoClock, SDPFmtpLine: "profile-id=0"}
	// 遅れて届く切替前の映像を識別するため、モニターごとにトラックを分ける。
	for index := range count {
		track, err := webrtc.NewTrackLocalStaticRTP(capability, "screen-"+strconv.Itoa(index), "desktop-"+strconv.Itoa(index))
		if err != nil {
			return nil, err
		}

		sender, err := conn.AddTrack(track)
		if err != nil {
			return nil, err
		}

		senderVideo.senders = append(senderVideo.senders, sender)
		senderVideo.tracks = append(senderVideo.tracks, newTrack(track))
		go senderVideo.feedback(sender, index)
	}

	return senderVideo, nil
}

func (v *encodings) feedback(sender *webrtc.RTPSender, index int) {
	for {
		reports, _, err := sender.ReadRTCP()
		if err != nil {
			return
		}

		encodings := sender.GetParameters().Encodings
		if len(encodings) == 0 {
			continue
		}

		for _, report := range reports {
			ssrc := uint32(encodings[0].SSRC)
			if congested(report, ssrc) {
				v.losses[index].Store(true)
			}

			if keyframeRequested(report, ssrc) {
				v.requests[index].Store(true)
			}
		}
	}
}

func keyframeRequested(report rtcp.Packet, ssrc uint32) bool {
	switch report := report.(type) {
	case *rtcp.PictureLossIndication:
		return report.MediaSSRC == ssrc
	case *rtcp.FullIntraRequest:
		for _, entry := range report.FIR {
			if entry.SSRC == ssrc {
				return true
			}
		}
	}

	return false
}

func (v *video) request(index int) {
	if v != nil && index >= 0 && index < len(v.requests) {
		v.requests[index].Store(true)
	}
}

// 受信スレッドでエンコーダーを操作すると、処理中の画像と競合する。
func (v *video) refresh(index int) {
	const interval = 500 * time.Millisecond
	if len(v.requests) == 0 || time.Since(v.refreshed) < interval || !v.requests[index].Swap(false) {
		return
	}

	v.refreshed = time.Now()
	v.keyframe()
}

func (v *video) setRate(fps int) bool {
	if fps != normalFPS && fps != fastFPS || fps == v.fps || v.codec == "" {
		return false
	}

	v.fps = fps
	v.interval = time.Second / time.Duration(fps)

	return true
}
