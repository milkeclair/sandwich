package peer

import (
	"context"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/webrtc/v4"
)

const (
	gatherTimeout = 5 * time.Second
)

// New はTURNを使わずに直接接続を試みます。
func New() (*webrtc.PeerConnection, error) {
	engine := &webrtc.MediaEngine{}
	if err := engine.RegisterDefaultCodecs(); err != nil {
		return nil, err
	}
	registry := &interceptor.Registry{}
	if err := webrtc.RegisterDefaultInterceptors(engine, registry); err != nil {
		return nil, err
	}
	delay := webrtc.RTPHeaderExtensionCapability{URI: delayURI}
	if err := engine.RegisterHeaderExtension(delay, webrtc.RTPCodecTypeVideo); err != nil {
		return nil, err
	}
	registry.Add(delayFactory{})
	api := webrtc.NewAPI(webrtc.WithMediaEngine(engine), webrtc.WithInterceptorRegistry(registry))
	return api.NewPeerConnection(webrtc.Configuration{ICEServers: []webrtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478"}}}})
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
