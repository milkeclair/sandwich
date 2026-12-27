//go:build integration

package peer

import (
	"context"
	"net"

	"github.com/pion/webrtc/v4"
)

// NewLoopbackLink makes an authenticated test link without a discovery server.
func NewLoopbackLink(ctx context.Context, recovery Recovery) (*Link, error) {
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetIPFilter(func(ip net.IP) bool { return ip.IsLoopback() })

	return newLink(ctx, recovery, network{settings: settings})
}
