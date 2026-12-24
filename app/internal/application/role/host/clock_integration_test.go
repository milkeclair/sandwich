//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"context"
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

type exchange struct {
	from, target *webrtc.PeerConnection
}

func (pair exchange) deliver(t *testing.T, desc webrtc.SessionDescription) {
	t.Helper()

	ready := webrtc.GatheringCompletePromise(pair.from)
	if err := pair.from.SetLocalDescription(desc); err != nil {
		t.Fatal(err)
	}

	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("ICE候補を取得できません")
	}

	if err := pair.target.SetRemoteDescription(*pair.from.LocalDescription()); err != nil {
		t.Fatal(err)
	}
}

type arrival struct {
	stamp uint32
	at    time.Time
	last  bool
}

func observeTrack(ctx context.Context, receiver *webrtc.PeerConnection) <-chan arrival {
	received := make(chan arrival, 256)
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

	return received
}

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

func videoLoop(t *testing.T) (*video, *webrtc.PeerConnection, <-chan arrival) {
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

	return stream, receiver, received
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

func (sender *pacer) writeFrame(t *testing.T, frame videoFrame) {
	t.Helper()

	if err := sender.send(t.Context(), frame); err != nil {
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
	stream, _, received := videoLoop(t)
	stream.setRate(60)
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	start := time.Now()
	sender := pacer{bps: targetBPS}
	defer sender.stop()
	sender.writeFrame(t, videoFrame{stream: stream.tracks[0], encoded: frame, captured: start, elapsed: 0, metrics: nil})
	first := readFrame(t, received)
	time.Sleep(100 * time.Millisecond)
	large := append(frame, make([]byte, 24000)...)
	now := time.Now()
	sender.writeFrame(t, videoFrame{stream: stream.tracks[0], encoded: large, captured: now, elapsed: 0, metrics: nil})
	second := readFrame(t, received)
	actual := time.Duration(second.stamp-first.stamp) * time.Second / videoClock
	elapsed := now.Sub(start)
	t.Logf("elapsed=%v RTP=%v", elapsed, actual)

	if actual < elapsed-time.Millisecond || actual > elapsed+time.Millisecond {
		t.Fatal("RTP時刻が取得間隔と不一致")
	}
}
