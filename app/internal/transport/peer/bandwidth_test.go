package peer

import (
	"strings"
	"testing"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func link(t *testing.T, b *Bandwidth) *webrtc.PeerConnection {
	t.Helper()
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetInterfaceFilter(func(name string) bool { return name == "lo0" || name == "lo" || name == "Loopback Pseudo-Interface 1" })

	conn, err := connect(b, settings, webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

func negotiate(t *testing.T, local, remote *webrtc.PeerConnection, description webrtc.SessionDescription) {
	t.Helper()

	ready := webrtc.GatheringCompletePromise(local)
	if err := local.SetLocalDescription(description); err != nil {
		t.Fatal(err)
	}

	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("候補を取得できない")
	}

	if err := remote.SetRemoteDescription(*local.LocalDescription()); err != nil {
		t.Fatal(err)
	}
}

func startVideo(t *testing.T, b *Bandwidth) *webrtc.TrackLocalStaticSample {
	t.Helper()
	sender, receiver := link(t, b), link(t, nil)

	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP9, ClockRate: 90000}, "screen-0", "desktop-0")
	if err != nil {
		t.Fatal(err)
	}

	output, err := sender.AddTrack(track)
	if err != nil {
		t.Fatal(err)
	}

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

	offer, err := sender.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	negotiate(t, sender, receiver, offer)

	answer, err := receiver.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(answer.SDP, "transport-wide-cc") || !strings.Contains(answer.SDP, " transport-cc") {
		t.Fatal("TWCCが合意されていません")
	}

	negotiate(t, receiver, sender, answer)

	return track
}

func TestTransportFeedback(t *testing.T) {
	var estimate Bandwidth
	track := startVideo(t, &estimate)
	encoded := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()

	for {
		select {
		case <-ticker.C:
			if err := track.WriteSample(media.Sample{Data: encoded, Duration: 20 * time.Millisecond}); err != nil {
				t.Fatal(err)
			}

			if estimate.received.Load() && estimate.Target() != initialBPS {
				t.Log("TWCC受信後の推定bps", estimate.Target())

				return
			}
		case <-deadline.C:
			t.Fatalf("通知=%t 推定=%d", estimate.received.Load(), estimate.Target())
		}
	}
}

func TestNoFeedback(t *testing.T) {
	var estimate Bandwidth
	sender := link(t, &estimate)
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetInterfaceFilter(func(name string) bool { return name == "lo0" || name == "lo" || name == "Loopback Pseudo-Interface 1" })
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settings), webrtc.WithInterceptorRegistry(&interceptor.Registry{}))

	receiver, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = receiver.Close() }()
	received := make(chan struct{})
	receiver.OnTrack(func(in *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		if _, _, err := in.ReadRTP(); err == nil {
			close(received)
		}
	})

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

	negotiate(t, sender, receiver, offer)

	answer, err := receiver.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(answer.SDP, "transport-wide-cc") {
		t.Fatal("未対応端末の条件を満たしていません")
	}

	negotiate(t, receiver, sender, answer)
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()

	for {
		select {
		case <-received:
			if got := estimate.Target(); got != initialBPS {
				t.Fatal(got)
			}

			return
		case <-ticker.C:
			frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
			if err := track.WriteSample(media.Sample{Data: frame, Duration: 20 * time.Millisecond}); err != nil {
				t.Fatal(err)
			}
		case <-timeout.C:
			t.Fatal("TWCC未対応の受信側へ届かない")
		}
	}
}
