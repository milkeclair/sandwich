package viewer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func loop(t *testing.T) *webrtc.PeerConnection {
	t.Helper()
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settings))
	conn, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestDesktop(t *testing.T) {
	frame := []byte{0, 1, 2}
	exchange(t, webrtc.MimeTypeVP8, frame, frame)
}

func TestVP9(t *testing.T) {
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	exchange(t, webrtc.MimeTypeVP9, frame, frame)
}

func TestAVC(t *testing.T) {
	exchange(t, webrtc.MimeTypeH264, []byte{0, 0, 0, 1, 0x65, 1, 2}, []byte{0, 0, 0, 3, 0x65, 1, 2})
}

func exchange(t *testing.T, mime string, frame, want []byte) {
	t.Helper()
	left := loop(t)
	right := loop(t)
	input := make(chan string, 1)
	dc, err := left.CreateDataChannel("desktop", nil)
	if err != nil {
		t.Fatal(err)
	}
	dc.OnMessage(func(msg webrtc.DataChannelMessage) { input <- string(msg.Data) })
	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: mime, ClockRate: 90000}, "screen-1", "desktop-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = left.AddTrack(track); err != nil {
		t.Fatal(err)
	}
	offer, err := left.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	ready := webrtc.GatheringCompletePromise(left)
	if err = left.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}
	<-ready
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	events := make(chan event, 24)
	call := &stream{peer: right, reply: func(raw string) {
		var message event
		if json.Unmarshal([]byte(raw), &message) == nil {
			select {
			case events <- message:
			case <-ctx.Done():
			}
		}
	}}
	call.listen(ctx)
	if err = call.answer(ctx, left.LocalDescription().SDP); err != nil {
		t.Fatal(err)
	}
	verify(ctx, t, left, call, track, events, input, frame, want, mime)
}

func verify(ctx context.Context, t *testing.T, left *webrtc.PeerConnection, call *stream, track *webrtc.TrackLocalStaticSample, events <-chan event, input <-chan string, frame, want []byte, mime string) {
	t.Helper()
	for {
		select {
		case msg := <-events:
			switch msg.Kind {
			case "answer":
				if err := left.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: msg.Value}); err != nil {
					t.Fatal(err)
				}
			case "open":
				sendFrames(t, track, frame)
			case "frame":
				if msg.Screen != 1 || msg.Codec != mime || msg.Value != base64.StdEncoding.EncodeToString(want) {
					t.Fatal("モニター別のRTP復元に失敗")
				}
				if !call.send("input") {
					t.Fatal("入力を送信できない")
				}
			case "end":
				t.Fatal(msg.Value)
			}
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

func sendFrames(t *testing.T, track *webrtc.TrackLocalStaticSample, frame []byte) {
	t.Helper()
	for range 2 {
		if err := track.WriteSample(media.Sample{Data: frame, Duration: 50 * time.Millisecond}); err != nil {
			t.Fatal(err)
		}
	}
}
