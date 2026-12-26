package viewer

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func TestPictureLoss(t *testing.T) {
	left := loop(t)

	track, err := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: videoClock}, "screen-0", "desktop-0")
	if err != nil {
		t.Fatal(err)
	}

	sender, err := left.AddTrack(track)
	if err != nil {
		t.Fatal(err)
	}

	connectTrack(t, left)

	if err = track.WriteRTP(packet(packetTime{seq: 1, stamp: 0}, 0x0c, 0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0)); err != nil {
		t.Fatal(err)
	}

	if err = track.WriteRTP(packet(packetTime{seq: 2, stamp: 18000}, 0x4c, 0x86)); err != nil {
		t.Fatal(err)
	}

	if err = track.WriteRTP(packet(packetTime{seq: 4, stamp: 24000}, 0x4c, 0x86)); err != nil {
		t.Fatal(err)
	}

	if err = track.WriteRTP(packet(packetTime{seq: 5, stamp: 27000}, 0x4c, 0x86)); err != nil {
		t.Fatal(err)
	}

	expectLoss(t, sender)
}

func expectLoss(t *testing.T, sender *webrtc.RTPSender) {
	t.Helper()

	if err := sender.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}

	for {
		reports, _, err := sender.ReadRTCP()
		if err != nil {
			t.Fatalf("欠落を送信元に通知できない: %v", err)
		}

		for _, report := range reports {
			if loss, ok := report.(*rtcp.PictureLossIndication); ok && loss.MediaSSRC == uint32(sender.GetParameters().Encodings[0].SSRC) {
				return
			}
		}
	}
}

func connectTrack(t *testing.T, left *webrtc.PeerConnection) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	connected := make(chan struct{}, 1)
	left.OnConnectionStateChange(func(phase webrtc.PeerConnectionState) {
		if phase == webrtc.PeerConnectionStateConnected {
			connected <- struct{}{}
		}
	})

	offer := localOffer(t, left)
	var answer event
	call := &stream{peer: loop(t), reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) == nil && msg.Kind == "answer" {
			answer = msg
		}
	}}
	call.listen(ctx)

	if err := call.answer(ctx, offer); err != nil {
		t.Fatal(err)
	}

	if err := left.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: answer.Value}); err != nil {
		t.Fatal(err)
	}

	select {
	case <-connected:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestInitialLoss(t *testing.T) {
	left := loop(t)

	track, err := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: videoClock}, "screen-0", "desktop-0")
	if err != nil {
		t.Fatal(err)
	}

	sender, err := left.AddTrack(track)
	if err != nil {
		t.Fatal(err)
	}

	connectTrack(t, left)

	// 最初のキーフレームが丸ごと失われると、受信したパケットの連番は途切れない。
	if err := track.WriteRTP(packet(packetTime{seq: 2, stamp: 3000}, 0x4c, 0x86)); err != nil {
		t.Fatal(err)
	}

	if err := track.WriteRTP(packet(packetTime{seq: 3, stamp: 6000}, 0x4c, 0x86)); err != nil {
		t.Fatal(err)
	}

	expectLoss(t, sender)
}

func TestDecoderRefresh(t *testing.T) {
	left := loop(t)

	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: videoClock}, "screen-1", "desktop-1")
	if err != nil {
		t.Fatal(err)
	}

	sender, err := left.AddTrack(track)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	trial := playLocal(ctx, t, left)
	answer := <-trial.events

	if err := left.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: answer.Value}); err != nil {
		t.Fatal(err)
	}

	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}

	for {
		select {
		case <-ctx.Done():
			t.Fatal("テスト用の先頭画像が届きません")
		case msg := <-trial.events:
			if msg.Kind == "frame" {
				viewer := Session{active: trial.call}
				viewer.dispatch(event{Kind: "refresh", Screen: msg.Screen})
				expectLoss(t, sender)

				return
			}
		case <-time.After(20 * time.Millisecond):
			if err := track.WriteSample(media.Sample{Data: key, Duration: time.Second / 30}); err != nil {
				t.Fatal(err)
			}
		}
	}
}
