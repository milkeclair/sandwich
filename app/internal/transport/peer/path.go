package peer

import (
	"net/netip"

	"github.com/pion/webrtc/v4"
)

// Route は端末アドレスやICE候補の識別子を含まない接続内の経路情報。
type Route struct {
	Kind     string `json:"kind"`
	Revision uint64 `json:"revision"`
}

const unknownRoute = "unknown"

func (b *Bandwidth) Route() Route {
	if b != nil {
		if current := b.path.Load(); current != nil {
			return *current
		}
	}

	return Route{Kind: unknownRoute}
}

func (b *Bandwidth) selected(pair *webrtc.ICECandidatePair) {
	next := Route{Kind: classify(pair), Revision: b.Route().Revision + 1}
	b.received.Store(0)
	b.path.Store(&next)
}

func classify(pair *webrtc.ICECandidatePair) string {
	if pair == nil || pair.Local == nil || pair.Remote == nil {
		return unknownRoute
	}

	local, err := netip.ParseAddr(pair.Local.Address)
	if err != nil {
		return unknownRoute
	}

	remote, err := netip.ParseAddr(pair.Remote.Address)
	if err != nil {
		return unknownRoute
	}

	return scope(local.Unmap().WithZone(""), remote.Unmap().WithZone(""))
}

func nearby(addr netip.Addr) bool {
	return addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLoopback()
}

// VPNやNATの折り返しは候補だけでは区別できない。経路表示は画質制御に使わない。
func scope(local, remote netip.Addr) string {
	if local.BitLen() != remote.BitLen() || remote.IsUnspecified() || remote.IsMulticast() || local.IsUnspecified() || local.IsMulticast() {
		return unknownRoute
	}

	const subnet = 64
	if nearby(local) && nearby(remote) || local.Is6() && netip.PrefixFrom(local, subnet).Contains(remote) {
		return "lan"
	}

	if remote.IsGlobalUnicast() && !remote.IsPrivate() {
		return "wan"
	}

	return unknownRoute
}
