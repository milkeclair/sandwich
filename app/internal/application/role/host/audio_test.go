package host

import (
	"strings"
	"testing"

	"github.com/pion/webrtc/v4"
)

func TestAudioOffer(t *testing.T) {
	conn, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	if attachAudio(conn) == nil {
		t.Fatal("音声トラックを作成できません")
	}

	offer, err := conn.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(offer.SDP, "opus/48000/2") || !strings.Contains(offer.SDP, "a=sendonly") {
		t.Fatal("Opus送信専用の提案がありません")
	}
}
