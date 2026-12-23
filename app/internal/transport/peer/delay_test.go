package peer

import (
	"bytes"
	"strings"
	"testing"

	"github.com/pion/interceptor"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v4"
)

func TestVideoOffer(t *testing.T) {
	conn, err := New()
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	if _, err = conn.AddTransceiverFromKind(webrtc.RTPCodecTypeVideo, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendonly}); err != nil {
		t.Fatal(err)
	}

	offer, err := conn.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(offer.SDP, "http://www.webrtc.org/experiments/rtp-hdrext/playout-delay") {
		t.Fatal("映像の再生遅延を交渉できません")
	}
}

func writeHeader(t *testing.T, ext interceptor.RTPHeaderExtension) *rtp.Header {
	t.Helper()

	hook, err := (delayFactory{}).NewInterceptor("video")
	if err != nil {
		t.Fatal(err)
	}

	info := &interceptor.StreamInfo{RTPHeaderExtensions: []interceptor.RTPHeaderExtension{ext}}
	var sent *rtp.Header

	writer := hook.BindLocalStream(info, interceptor.RTPWriterFunc(func(header *rtp.Header, payload []byte, _ interceptor.Attributes) (int, error) {
		sent = header

		return len(payload), nil
	}))
	if _, err = writer.Write(&rtp.Header{}, []byte{1}, nil); err != nil {
		t.Fatal(err)
	}

	if sent == nil {
		t.Fatal("パケットが届きません")
	}

	return sent
}

func TestImmediatePlayout(t *testing.T) {
	header := writeHeader(t, interceptor.RTPHeaderExtension{URI: delayURI, ID: 7})
	if payload := header.GetExtension(7); !bytes.Equal(payload, []byte{0, 0, 0}) {
		t.Fatalf("再生遅延 = %x", payload)
	}
}

func TestUnsupportedPlayout(t *testing.T) {
	header := writeHeader(t, interceptor.RTPHeaderExtension{URI: "urn:ietf:params:rtp-hdrext:sdes:mid", ID: 7})
	if header.Extension {
		t.Fatal("未交渉の拡張が追加されました")
	}
}
