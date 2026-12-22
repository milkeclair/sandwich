package viewer

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
	"github.com/milkeclair/sandwich/app/internal/media/opus"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func TestPlayback(t *testing.T) {
	left, right := loop(t), loop(t)
	track := audioTrack(t, left)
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
				if err := track.WriteSample(media.Sample{Data: tone(t), Duration: 10 * time.Millisecond}); err != nil {
					t.Fatal(err)
				}
			case "audio":
				raw, err := base64.StdEncoding.DecodeString(msg.Value)
				if err != nil || len(raw) != audio.Size || !audible(raw) {
					t.Fatal("音声が一致しません")
				}

				return
			case "end":
				t.Fatal(msg.Value)
			}
		}
	}
}

func audible(encodedAudio []byte) bool {
	for i := 0; i < len(encodedAudio); i += 2 {
		var sample int16
		if _, err := binary.Decode(encodedAudio[i:], binary.LittleEndian, &sample); err != nil {
			return false
		}

		if sample > 1000 {
			return true
		}
	}

	return false
}

func tone(t *testing.T) []byte {
	t.Helper()

	var packet audio.Packet
	for i := range len(packet) / 2 {
		sample := int16(8000 * math.Sin(2*math.Pi*1000*float64(i)/48000))
		if _, err := binary.Encode(packet[i*2:], binary.LittleEndian, sample); err != nil {
			t.Fatal(err)
		}
	}

	enc := opus.NewEncoder()
	if enc == nil {
		t.Fatal("初期化失敗")
	}

	defer enc.Close()

	return enc.Encode(packet)
}

func audioTrack(t *testing.T, left *webrtc.PeerConnection) *webrtc.TrackLocalStaticSample {
	t.Helper()

	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus, ClockRate: 48000, Channels: 2}, "audio", "playback")
	if err != nil {
		t.Fatal(err)
	}

	if _, err = left.AddTransceiverFromTrack(track, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendonly}); err != nil {
		t.Fatal(err)
	}

	return track
}
