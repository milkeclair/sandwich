package peer

import (
	"context"
	"time"

	"github.com/pion/webrtc/v4"
)

const (
	gatherTimeout = 5 * time.Second
)

// New はTURNを使わずに直接接続を試みます。
func New() (*webrtc.PeerConnection, error) {
	return webrtc.NewPeerConnection(webrtc.Configuration{ICEServers: []webrtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478"}}}})
}

// Offer はICE候補をまとめて送るため収集を待ちます。
func Offer(ctx context.Context, conn *webrtc.PeerConnection) (*webrtc.SessionDescription, error) {
	offer, err := conn.CreateOffer(nil)
	if err != nil {
		return nil, err
	}
	ready := webrtc.GatheringCompletePromise(conn)
	if err = conn.SetLocalDescription(offer); err != nil {
		return nil, err
	}
	timer := time.NewTimer(gatherTimeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ready:
	case <-timer.C:
	}
	return conn.LocalDescription(), nil
}
