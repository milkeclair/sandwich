//go:build android

package audio

import (
	"context"
	"sync/atomic"
)

var active atomic.Pointer[chan Packet]

func capture(ctx context.Context, send func(Packet)) {
	const capacity = 3
	packets := make(chan Packet, capacity)
	active.Store(&packets)
	defer active.CompareAndSwap(&packets, nil)

	for {
		select {
		case <-ctx.Done():
			return
		case p := <-packets:
			send(p)
		}
	}
}

// Publish はAndroidの再生音を現在の接続にだけ渡す。
func Publish(p Packet) {
	if dst := active.Load(); dst != nil {
		select {
		case *dst <- p:
		default:
		}
	}
}
