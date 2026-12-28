package peer

import (
	"context"
	"crypto/ed25519"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/pion/webrtc/v4"
)

// Offer は受信側が作成した接続情報だけに署名する。
func (link *Link) Offer(ctx context.Context, key ed25519.PrivateKey) (authentication.Description, error) {
	if link.conn.LocalDescription() != nil {
		return authentication.Description{}, pairing.ErrKey
	}

	if link.Purpose() == authentication.PhysicalSignIn {
		if err := link.offerSignInVideo(); err != nil {
			return authentication.Description{}, err
		}
	}

	offer, err := Offer(ctx, link.conn)
	if err != nil {
		return authentication.Description{}, err
	}

	marked, err := mark(offer.SDP, link.recovery.Purpose)
	if err != nil {
		return authentication.Description{}, err
	}

	offer = &webrtc.SessionDescription{Type: offer.Type, SDP: marked}

	return link.seal(ctx, key, offer)
}

func (link *Link) seal(ctx context.Context, key ed25519.PrivateKey, desc *webrtc.SessionDescription) (authentication.Description, error) {
	if err := link.recovery.check(ctx); err != nil {
		return authentication.Description{}, err
	}

	return link.recovery.sign(key, desc)
}

// Answer は操作側が接続先を確認してから応答を作成する。
func (link *Link) Answer(ctx context.Context, key ed25519.PrivateKey, offer authentication.Description) (authentication.Description, error) {
	if OfferPurpose(offer.SDP) != link.recovery.Purpose {
		return authentication.Description{}, pairing.ErrKey
	}

	if err := link.accept(ctx, offer, webrtc.SDPTypeOffer); err != nil {
		return authentication.Description{}, err
	}

	if link.Purpose() == authentication.PhysicalSignIn {
		link.receiveSignInVideo()
	}

	answer, err := link.conn.CreateAnswer(nil)
	if err != nil {
		return authentication.Description{}, err
	}

	if err := link.gatherAnswer(ctx, answer); err != nil {
		return authentication.Description{}, err
	}

	signed, err := link.seal(ctx, key, link.conn.LocalDescription())
	link.accepted = err == nil

	return signed, err
}

func (link *Link) gatherAnswer(ctx context.Context, answer webrtc.SessionDescription) error {
	ready := webrtc.GatheringCompletePromise(link.conn)
	if err := link.conn.SetLocalDescription(answer); err != nil {
		return err
	}

	timer := time.NewTimer(gatherTimeout)
	defer timer.Stop()

	select {
	case <-ready:
	case <-timer.C:
	case <-ctx.Done():
		return ctx.Err()
	case <-link.done:
		return ErrClosed
	}

	return nil
}

// Accept は受信側で今回の要求に対応する応答を検証する。
func (link *Link) Accept(ctx context.Context, answer authentication.Description) error {
	if link.conn.SignalingState() != webrtc.SignalingStateHaveLocalOffer {
		return pairing.ErrKey
	}

	if err := link.accept(ctx, answer, webrtc.SDPTypeAnswer); err != nil {
		return err
	}

	link.accepted = true

	return nil
}

func (link *Link) accept(ctx context.Context, desc authentication.Description, kind webrtc.SDPType) error {
	recovery := link.recovery
	if link.conn.RemoteDescription() != nil || desc.Type != kind.String() || desc.Local != recovery.Remote || desc.Remote != recovery.Local {
		return pairing.ErrKey
	}

	desc.Local, desc.Remote = recovery.Local, recovery.Remote
	if err := desc.Verify(authentication.Recipient{Purpose: recovery.Purpose, Origin: recovery.Origin, Self: recovery.Self, Peer: recovery.Target}); err != nil {
		return err
	}

	if err := recovery.check(ctx); err != nil {
		return err
	}

	return link.conn.SetRemoteDescription(webrtc.SessionDescription{Type: kind, SDP: desc.SDP})
}
