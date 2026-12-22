package host

import (
	"strconv"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

type source interface {
	snapshot(capture.Display, int, *resolution, *timings) ([]byte, time.Duration)
	reset()
	keyframe()
}
type video struct {
	source
	codec     string
	tracks    []*webrtc.TrackLocalStaticSample
	requests  []atomic.Bool
	next      []time.Time
	previous  int
	refreshed time.Time
	interval  time.Duration
	fps       int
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
	senderVideo.next = make([]time.Time, count)
	senderVideo.requests = make([]atomic.Bool, count)
	capability := webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: videoClock, SDPFmtpLine: "profile-id=0"}
	// 遅れて届く切替前の映像を識別するため、モニターごとにトラックを分ける。
	for index := range count {
		track, err := webrtc.NewTrackLocalStaticSample(capability, "screen-"+strconv.Itoa(index), "desktop-"+strconv.Itoa(index))
		if err != nil {
			return nil, err
		}
		sender, err := conn.AddTrack(track)
		if err != nil {
			return nil, err
		}
		senderVideo.tracks = append(senderVideo.tracks, track)
		go feedback(sender, &senderVideo.requests[index])
	}
	return senderVideo, nil
}

func feedback(sender *webrtc.RTPSender, requested *atomic.Bool) {
	for {
		reports, _, err := sender.ReadRTCP()
		if err != nil {
			return
		}
		for _, report := range reports {
			if _, ok := report.(*rtcp.PictureLossIndication); ok {
				requested.Store(true)
			}
		}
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

func (v *video) gap(index int, now time.Time) time.Duration {
	next := v.next[index]
	switched := v.previous != index
	v.previous = index
	v.next[index] = now.Add(v.interval)
	if !switched || next.IsZero() || !now.After(next) {
		return 0
	}
	return now.Sub(next)
}

func (v *video) write(index int, data []byte) error {
	if pause := v.gap(index, time.Now()); pause > 0 {
		// 空のサンプルで休止分を進め、受信側が復帰後の映像を遅着と判定するのを防ぐ。
		if err := v.tracks[index].WriteSample(media.Sample{Duration: pause}); err != nil {
			return err
		}
	}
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
