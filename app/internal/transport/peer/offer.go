package peer

import (
	"context"
	"github.com/pion/webrtc/v4"
	"time"
)

func New() (*webrtc.PeerConnection, error) {
	return webrtc.NewPeerConnection(webrtc.Configuration{ICEServers: []webrtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478"}}}})
}

func Offer(ctx context.Context, p *webrtc.PeerConnection) (*webrtc.SessionDescription, error) {
	offer, err := p.CreateOffer(nil)
	if err != nil {
		return nil, err
	}
	ready := webrtc.GatheringCompletePromise(p)
	if err = p.SetLocalDescription(offer); err != nil {
		return nil, err
	}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ready:
	case <-timer.C:
	}
	return p.LocalDescription(), nil
}
