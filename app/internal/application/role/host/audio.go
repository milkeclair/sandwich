package host

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
	"github.com/milkeclair/sandwich/app/internal/media/opus"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

func channels(conn *webrtc.PeerConnection) (*webrtc.TrackLocalStaticSample, *webrtc.DataChannel, error) {
	track := attachAudio(conn)
	channel, err := conn.CreateDataChannel("desktop", nil)

	return track, channel, err
}

func attachAudio(conn *webrtc.PeerConnection) *webrtc.TrackLocalStaticSample {
	// RFC 7587ではモノラルでもSDPの表記はopus/48000/2。
	const rate, channels = 48000, 2
	capability := webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus, ClockRate: rate, Channels: channels}

	track, err := webrtc.NewTrackLocalStaticSample(capability, "audio", "playback")
	if err != nil {
		return nil
	}

	transceiver, err := conn.AddTransceiverFromTrack(track, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionSendonly})
	if err != nil {
		return nil
	}

	sender := transceiver.Sender()
	go func() {
		for {
			if _, _, err := sender.ReadRTCP(); err != nil {
				return
			}
		}
	}()

	return track
}

func (s *suspension) shareAudio(parent context.Context, track *webrtc.TrackLocalStaticSample) func() {
	if track == nil {
		return func() {}
	}

	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	go func() {
		defer close(done)

		enc := opus.NewEncoder()
		if enc == nil {
			return
		}

		defer enc.Close()
		audio.Stream(ctx, func(packet audio.Packet) {
			if ctx.Err() != nil || s.paused.Load() {
				return
			}

			encodedAudio := enc.Encode(packet)

			const interval = 10 * time.Millisecond
			if len(encodedAudio) == 0 || track.WriteSample(media.Sample{Data: encodedAudio, Duration: interval}) != nil {
				cancel()
			}
		})
	}()

	return func() { cancel(); <-done }
}
