package host

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
	"github.com/pion/webrtc/v4"
)

func shareAudio(parent context.Context, peer *webrtc.PeerConnection) func() {
	// 操作の再送待ちと分離し、遅れた音を後から再生しない。
	retries := uint16(0)
	channel, err := peer.CreateDataChannel("audio", &webrtc.DataChannelInit{MaxRetransmits: &retries})
	if err != nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(parent)
	ready := make(chan struct{})
	done := make(chan struct{})
	channel.OnClose(cancel)
	channel.OnOpen(func() { close(ready) })
	go func() {
		defer close(done)
		select {
		case <-ctx.Done():
			return
		case <-ready:
		}
		audio.Stream(ctx, func(p audio.Packet) {
			if ctx.Err() == nil && channel.BufferedAmount() < 3*audio.Size {
				if err := channel.Send(p[:]); err != nil {
					cancel()
				}
			}
		})
	}()
	return func() { cancel(); <-done }
}
