//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func localPeer(t *testing.T) *webrtc.PeerConnection {
	t.Helper()
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetInterfaceFilter(func(name string) bool { return name == "lo0" || name == "lo" || name == "Loopback Pseudo-Interface 1" })
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settings))
	conn, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func deliver(t *testing.T, from, target *webrtc.PeerConnection, desc webrtc.SessionDescription, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	ready := webrtc.GatheringCompletePromise(from)
	if err = from.SetLocalDescription(desc); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("ICE候補を取得できません")
	}
	if err = target.SetRemoteDescription(*from.LocalDescription()); err != nil {
		t.Fatal(err)
	}
}

type arrival struct {
	stamp uint32
	at    time.Time
	last  bool
}

func videoLoop(t *testing.T) (*video, <-chan arrival) {
	t.Helper()
	sender, receiver := localPeer(t), localPeer(t)
	stream, err := attach(sender, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stream.reset)
	connected := make(chan struct{}, 1)
	sender.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		if state == webrtc.PeerConnectionStateConnected {
			select {
			case connected <- struct{}{}:
			default:
			}
		}
	})
	received := make(chan arrival, 256)
	ctx := t.Context()
	receiver.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		for {
			packet, _, err := track.ReadRTP()
			if err != nil {
				return
			}
			select {
			case received <- arrival{packet.Timestamp, time.Now(), packet.Marker}:
			case <-ctx.Done():
				return
			}
		}
	})
	offer, err := sender.CreateOffer(nil)
	deliver(t, sender, receiver, offer, err)
	answer, err := receiver.CreateAnswer(nil)
	deliver(t, receiver, sender, answer, err)
	select {
	case <-connected:
	case <-time.After(5 * time.Second):
		t.Fatal("WebRTC接続に失敗")
	}
	return stream, received
}

func readFrame(t *testing.T, received <-chan arrival) arrival {
	t.Helper()
	timeout := time.NewTimer(3 * time.Second)
	defer timeout.Stop()
	var first arrival
	count := 0
	for {
		select {
		case packet := <-received:
			if count == 0 {
				first = packet
			}
			count++
			if first.stamp != packet.stamp {
				t.Fatal("フレーム途中で時刻が変化")
			}
			if packet.last {
				t.Logf("%d packets span=%v", count, packet.at.Sub(first.at))
				return first
			}
		case <-timeout.C:
			t.Fatal("映像受信がタイムアウト")
		}
	}
}

func writeFrame(t *testing.T, sender *pacer, stream *video, data []byte, at time.Time) {
	t.Helper()
	if err := sender.send(t.Context(), videoFrame{stream: stream.tracks[0], encoded: data, captured: at, elapsed: 0, metrics: nil}); err != nil {
		t.Fatal(err)
	}
	for sender.wait != nil {
		select {
		case <-sender.wait:
			if err := sender.flush(t.Context()); err != nil {
				t.Fatal(err)
			}
		case <-t.Context().Done():
			t.Fatal("送信を中止")
		}
	}
}

func TestVideoClock(t *testing.T) {
	stream, received := videoLoop(t)
	stream.setRate(60)
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	start := time.Now()
	sender := pacer{bps: targetBPS}
	defer sender.stop()
	writeFrame(t, &sender, stream, frame, start)
	first := readFrame(t, received)
	time.Sleep(100 * time.Millisecond)
	large := append(frame, make([]byte, 24000)...)
	now := time.Now()
	writeFrame(t, &sender, stream, large, now)
	second := readFrame(t, received)
	actual := time.Duration(second.stamp-first.stamp) * time.Second / videoClock
	elapsed := now.Sub(start)
	t.Logf("elapsed=%v RTP=%v", elapsed, actual)
	if actual < elapsed-time.Millisecond || actual > elapsed+time.Millisecond {
		t.Fatal("RTP時刻が取得間隔と不一致")
	}
}
