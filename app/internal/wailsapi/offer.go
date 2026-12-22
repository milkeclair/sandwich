package wailsapi

import (
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

// SignOffer は共有開始時に許可した相手と今回の接続に限定して署名する。
func (d *Devices) SignOffer(local, sdp string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	check := &d.connection.comparison
	if d.closed || check.side.viewer || !check.progress.started || !check.consent.allowed || check.proof.verified || check.side.local != local {
		return "", pairing.ErrKey
	}

	select {
	case <-check.side.done:
		return "", pairing.ErrKey
	default:
	}

	desc := authentication.Description{Type: offerType, Local: local, Remote: check.side.remote, SDP: sdp}

	return desc.Seal(authentication.Sender{Purpose: authentication.Desktop, Origin: d.profile.origin, Key: d.profile.key, Peer: check.side.device})
}
