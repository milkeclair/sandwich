package viewer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
	"github.com/pion/webrtc/v4"
)

func TestPlayback(t *testing.T) {
	left, right := loop(t), loop(t)
	var packet audio.Packet
	packet[0] = 0xff
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	events := make(chan event, 8)
	call := &stream{peer: right, reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) == nil {
			select {
			case events <- msg:
			case <-ctx.Done():
			}
		}
	}}
	call.listen(ctx)
	if _, err := left.CreateDataChannel("desktop", nil); err != nil {
		t.Fatal(err)
	}
	offer, err := left.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	ready := webrtc.GatheringCompletePromise(left)
	if err := left.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}
	<-ready
	if err := call.answer(ctx, left.LocalDescription().SDP); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case msg := <-events:
			switch msg.Kind {
			case "answer":
				if err := left.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: msg.Value}); err != nil {
					t.Fatal(err)
				}
			case "open":
				sendPacket(t, left, packet)
			case "audio":
				if msg.Value != base64.StdEncoding.EncodeToString(packet[:]) {
					t.Fatal("音声が一致しません")
				}
				return
			case "end":
				t.Fatal(msg.Value)
			}
		}
	}
}

func sendPacket(t *testing.T, left *webrtc.PeerConnection, packet audio.Packet) {
	t.Helper()
	zero := uint16(0)
	ch, err := left.CreateDataChannel("audio", &webrtc.DataChannelInit{MaxRetransmits: &zero})
	if err != nil {
		t.Fatal(err)
	}
	ch.OnOpen(func() {
		if err := ch.Send(packet[:]); err != nil {
			t.Error(err)
		}
	})
}
