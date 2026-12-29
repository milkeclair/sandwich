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
	return connect(nil, network{config: config()})
}

// NewSender はこの接続に限って送信側の帯域推定を有効にする。
func NewSender(repairs interceptor.Factory) (*webrtc.PeerConnection, *Bandwidth, error) {
	estimate := new(Bandwidth)
	conn, err := connect(estimate, network{config: config(), repairs: repairs})

	return conn, estimate, err
}

func config() webrtc.Configuration {
	return webrtc.Configuration{ICEServers: []webrtc.ICEServer{{URLs: []string{"stun:stun.cloudflare.com:3478"}}}}
}

type network struct {
	repairs  interceptor.Factory
	settings webrtc.SettingEngine
	config   webrtc.Configuration
}

func connect(estimate *Bandwidth, route network) (*webrtc.PeerConnection, error) {
	engine := &webrtc.MediaEngine{}
	if err := engine.RegisterDefaultCodecs(); err != nil {
		return nil, err
	}

	registry := &interceptor.Registry{}
	if estimate != nil {
		if err := estimate.install(engine, registry); err != nil {
			return nil, err
		}
	}

	if route.repairs != nil {
		registry.Add(route.repairs)
	}

	if err := webrtc.RegisterDefaultInterceptors(engine, registry); err != nil {
		return nil, err
	}

	delay := webrtc.RTPHeaderExtensionCapability{URI: delayURI}
	if err := engine.RegisterHeaderExtension(delay, webrtc.RTPCodecTypeVideo); err != nil {
		return nil, err
	}

	registry.Add(delayFactory{})
	api := webrtc.NewAPI(webrtc.WithMediaEngine(engine), webrtc.WithInterceptorRegistry(registry), webrtc.WithSettingEngine(route.settings))

	conn, err := api.NewPeerConnection(route.config)
	if err == nil && estimate != nil {
		conn.SCTP().Transport().ICETransport().OnSelectedCandidatePairChange(estimate.selected)
	}

	return conn, err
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
