//go:build integration && cgo && (windows || darwin || linux) && !android

package host

import (
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func TestAV1Transport(t *testing.T) {
	stream, receiver := videoLoop(t)
	if !stream.acceptsAV1() {
		t.Fatal("AV1の合意を検出できません")
	}

	stream.repairs = new(repairs)
	if err := stream.useAV1(stream.source); err != nil {
		t.Fatal(err)
	}

	// 復号は行わず、シーケンスヘッダーとフレームのRTP転送を確認する。
	frame := []byte{0x0a, 0x01, 0x00, 0x32, 0x02, 0x10, 0x00}
	sender := pacer{bps: targetBPS}
	defer sender.stop()
	sender.writeFrame(t, videoFrame{stream: stream.tracks[0], encoded: frame, captured: time.Now()})
	readFrame(t, receiver.received)

	track := receiver.conn.GetReceivers()[0].Track()
	if track == nil || track.Codec().MimeType != webrtc.MimeTypeAV1 {
		t.Fatal("AV1トラックとして届きません")
	}
}

func TestVP9Only(t *testing.T) {
	sender, receiver := localPeer(t), localPeer(t)

	stream, err := attach(sender, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.reset()

	offer, err := sender.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	exchange{from: sender, target: receiver}.deliver(t, offer)

	codec := webrtc.RTPCodecParameters{MimeType: webrtc.MimeTypeVP9, ClockRate: videoClock, SDPFmtpLine: "profile-id=0"}
	if err := receiver.GetTransceivers()[0].SetCodecPreferences([]webrtc.RTPCodecParameters{codec}); err != nil {
		t.Fatal(err)
	}

	answer, err := receiver.CreateAnswer(nil)
	if err != nil {
		t.Fatal(err)
	}

	exchange{from: receiver, target: sender}.deliver(t, answer)

	if stream.acceptsAV1() {
		t.Fatal("VP9だけを許可した相手にAV1を送信しようとしました")
	}
}
