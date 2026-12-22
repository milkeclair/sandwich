package viewer

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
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

	if err = track.WriteRTP(packet(1, 0, 0x0c, 0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0)); err != nil {
		t.Fatal(err)
	}

	if err = track.WriteRTP(packet(2, 18000, 0x4c, 0x86)); err != nil {
		t.Fatal(err)
	}

	if err = track.WriteRTP(packet(4, 24000, 0x4c, 0x86)); err != nil {
		t.Fatal(err)
	}

	if err = track.WriteRTP(packet(5, 27000, 0x4c, 0x86)); err != nil {
		t.Fatal(err)
	}

	if err = sender.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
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

	offer, err := left.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	ready := webrtc.GatheringCompletePromise(left)
	if err = left.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}

	<-ready
	var answer event
	call := &stream{peer: loop(t), reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) == nil && msg.Kind == "answer" {
			answer = msg
		}
	}}
	call.listen(ctx)

	if err = call.answer(ctx, left.LocalDescription().SDP); err != nil {
		t.Fatal(err)
	}

	if err = left.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: answer.Value}); err != nil {
		t.Fatal(err)
	}

	select {
	case <-connected:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
