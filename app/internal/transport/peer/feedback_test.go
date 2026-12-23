package peer

import (
	"strings"
	"testing"

	"github.com/pion/interceptor"
	"github.com/pion/webrtc/v4"
)

func silentReceiver(t *testing.T) (*webrtc.PeerConnection, <-chan struct{}) {
	t.Helper()
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetInterfaceFilter(func(name string) bool { return name == "lo0" || name == "lo" || name == "Loopback Pseudo-Interface 1" })
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settings), webrtc.WithInterceptorRegistry(&interceptor.Registry{}))

	receiver, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = receiver.Close() })
	received := make(chan struct{})
	receiver.OnTrack(func(in *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		if _, _, err := in.ReadRTP(); err == nil {
			close(received)
		}
	})

	return receiver, received
}

type videoPeers struct{ sender, receiver *webrtc.PeerConnection }

func silentTrack(t *testing.T, peers videoPeers) *webrtc.TrackLocalStaticSample {
	t.Helper()
	sender, receiver := peers.sender, peers.receiver

	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: 90000}, "screen-0", "desktop-0")
	if err != nil {
		t.Fatal(err)
	}

	if _, err = sender.AddTrack(track); err != nil {
		t.Fatal(err)
	}

	offer, err := sender.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	negotiate(t, negotiation{local: sender, remote: receiver, description: offer})

	answer, err := receiver.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(answer.SDP, "transport-wide-cc") {
		t.Fatal("未対応端末の条件を満たしていません")
	}

	negotiate(t, negotiation{local: receiver, remote: sender, description: answer})

	return track
}

func readVideo(output *webrtc.RTPSender, receiver *webrtc.PeerConnection) {
	go func() {
		for {
			if _, _, err := output.ReadRTCP(); err != nil {
				return
			}
		}
	}()
	receiver.OnTrack(func(in *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		for {
			if _, _, err := in.ReadRTP(); err != nil {
				return
			}
		}
	})
}
