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
	if d.closed || check.viewer || !check.started || !check.allowed || check.verified || check.local != local {
		return "", pairing.ErrKey
	}

	select {
	case <-check.done:
		return "", pairing.ErrKey
	default:
	}

	desc := authentication.Description{Type: offerType, Local: local, Remote: check.remote, SDP: sdp}

	return desc.Seal(authentication.Desktop, d.profile.origin, d.profile.key, check.device)
}
