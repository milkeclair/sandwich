package viewer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func loop(t *testing.T) *webrtc.PeerConnection {
	t.Helper()
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetIPFilter(func(ip net.IP) bool { return ip.IsLoopback() })
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settings))

	conn, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

func TestVP9(t *testing.T) {
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	exchange(t, frame)
}

func localOffer(t *testing.T, left *webrtc.PeerConnection) string {
	t.Helper()

	offer, err := left.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	ready := webrtc.GatheringCompletePromise(left)
	if err = left.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}

	<-ready

	return left.LocalDescription().SDP
}

type playbackTrial struct {
	left   *webrtc.PeerConnection
	call   *stream
	events chan event
}

func playLocal(ctx context.Context, t *testing.T, left *webrtc.PeerConnection) playbackTrial {
	t.Helper()
	offer := localOffer(t, left)
	events := make(chan event, 24)
	call := &stream{peer: loop(t), reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) == nil {
			select {
			case events <- msg:
			case <-ctx.Done():
			}
		}
	}}
	call.listen(ctx)

	if err := call.answer(ctx, offer); err != nil {
		t.Fatal(err)
	}

	return playbackTrial{left: left, call: call, events: events}
}

type videoTrial struct {
	playbackTrial
	track *webrtc.TrackLocalStaticSample
	frame []byte
}

func exchange(t *testing.T, frame []byte) *webrtc.PeerConnection {
	t.Helper()
	left := loop(t)

	input := make(chan string, 1)

	dc, err := left.CreateDataChannel("desktop", nil)
	if err != nil {
		t.Fatal(err)
	}

	dc.OnMessage(func(msg webrtc.DataChannelMessage) { input <- string(msg.Data) })

	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: videoClock}, "screen-1", "desktop-1")
	if err != nil {
		t.Fatal(err)
	}

	if _, err = left.AddTrack(track); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	trial := videoTrial{playbackTrial: playLocal(ctx, t, left), track: track, frame: frame}
	trial.verify(ctx, t, input)

	return trial.call.peer
}

func (trial videoTrial) verify(ctx context.Context, t *testing.T, input <-chan string) {
	t.Helper()

	for {
		select {
		case msg := <-trial.events:
			trial.handle(t, msg)
		case value := <-input:
			if value != "input" {
				t.Fatal(value)
			}

			return
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func (trial videoTrial) handle(t *testing.T, msg event) {
	t.Helper()

	switch msg.Kind {
	case "answer":
		if err := trial.left.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: msg.Value}); err != nil {
			t.Fatal(err)
		}
	case "open":
		trial.sendFrames(t)
	case "frame":
		if msg.Screen != 1 || msg.Codec != webrtc.MimeTypeVP9 || msg.Value != base64.StdEncoding.EncodeToString(trial.frame) {
			t.Fatal("モニター別のRTP復元に失敗")
		}

		if !trial.call.send("input") {
			t.Fatal("入力を送信できない")
		}
	case "end":
		t.Fatal(msg.Value)
	}
}

func (trial videoTrial) sendFrames(t *testing.T) {
	t.Helper()

	for range 2 {
		if err := trial.track.WriteSample(media.Sample{Data: trial.frame, Duration: 50 * time.Millisecond}); err != nil {
			t.Fatal(err)
		}
	}
}
