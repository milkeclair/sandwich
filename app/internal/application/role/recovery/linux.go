//go:build linux && !android

package recovery

import (
	"context"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/wayvnc"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

// WayVNC は両端がVNC用の接続を照合した後だけローカルの画面共有に接続する。
func WayVNC(ctx context.Context, link *peer.Link, socket *wayvnc.Socket) {
	defer link.Close()
	const startTimeout = 15 * time.Second
	start, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	remote, err := link.OpenVNC(start)
	if err != nil {
		return
	}
	name, err := os.Hostname()
	if err != nil {
		return
	}
	local, err := socket.Dial(start)
	if err != nil {
		return
	}
	if err := remote.SendName(start, name); err != nil {
		_ = local.Close()
		return
	}
	cancel()
	relay(ctx, remote, local)
}
