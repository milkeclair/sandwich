//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func whenConnected(sender *webrtc.PeerConnection) <-chan struct{} {
	connected := make(chan struct{}, 1)
	sender.OnConnectionStateChange(func(phase webrtc.PeerConnectionState) {
		if phase == webrtc.PeerConnectionStateConnected {
			select {
			case connected <- struct{}{}:
			default:
			}
		}
	})

	return connected
}

type videoReceiver struct {
	conn     *webrtc.PeerConnection
	received <-chan arrival
}

func videoLoop(t *testing.T) (*video, videoReceiver) {
	t.Helper()
	sender, receiver := localPeer(t), localPeer(t)

	stream, err := attach(sender, 1)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(stream.reset)
	connected := whenConnected(sender)
	received := observeTrack(t.Context(), receiver)

	offer, err := sender.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	exchange{from: sender, target: receiver}.deliver(t, offer)

	answer, err := receiver.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}

	exchange{from: receiver, target: sender}.deliver(t, answer)

	select {
	case <-connected:
	case <-time.After(5 * time.Second):
		t.Fatal("WebRTC接続に失敗")
	}

	return stream, videoReceiver{conn: receiver, received: received}
}
