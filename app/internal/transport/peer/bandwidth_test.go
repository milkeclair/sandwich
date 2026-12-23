package peer

import (
	"strings"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func link(t *testing.T, b *Bandwidth) *webrtc.PeerConnection {
	t.Helper()
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetInterfaceFilter(func(name string) bool { return name == "lo0" || name == "lo" || name == "Loopback Pseudo-Interface 1" })

	conn, err := connect(b, network{settings: settings})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

type negotiation struct {
	local, remote *webrtc.PeerConnection
	description   webrtc.SessionDescription
}

func negotiate(t *testing.T, step negotiation) {
	t.Helper()

	local, remote, description := step.local, step.remote, step.description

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

	readVideo(output, receiver)

	offer, err := sender.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	negotiate(t, negotiation{local: sender, remote: receiver, description: offer})

	answer, err := receiver.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(answer.SDP, "transport-wide-cc") || !strings.Contains(answer.SDP, " transport-cc") {
		t.Fatal("TWCCが合意されていません")
	}

	negotiate(t, negotiation{local: receiver, remote: sender, description: answer})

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
	receiver, received := silentReceiver(t)
	track := silentTrack(t, videoPeers{sender: sender, receiver: receiver})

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
