package viewer

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
	"github.com/milkeclair/sandwich/app/internal/media/opus"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func TestPlayback(t *testing.T) {
	left := loop(t)
	track := audioTrack(t, left)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	if _, err := left.CreateDataChannel("desktop", nil); err != nil {
		t.Fatal(err)
	}

	trial := playLocal(ctx, t, left)

	for {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case msg := <-trial.events:
			if msg.Kind == "audio" {
				raw, err := base64.StdEncoding.DecodeString(msg.Value)
				if err != nil || len(raw) != audio.Size || !audible(raw) {
					t.Fatal("音声が一致しません")
				}

				return
			}

			trial.audioEvent(t, audioSample{msg: msg, track: track})
		}
	}
}

type audioSample struct {
	msg   event
	track *webrtc.TrackLocalStaticSample
}

func (trial playbackTrial) audioEvent(t *testing.T, sample audioSample) {
	t.Helper()

	msg, track := sample.msg, sample.track
	switch msg.Kind {
	case "answer":
		if err := trial.left.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: msg.Value}); err != nil {
			t.Fatal(err)
		}
	case "open":
		if err := track.WriteSample(media.Sample{Data: tone(t), Duration: 10 * time.Millisecond}); err != nil {
			t.Fatal(err)
		}
	case "end":
		t.Fatal(msg.Value)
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
