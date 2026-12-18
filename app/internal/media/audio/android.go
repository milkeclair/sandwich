//go:build android

package audio

import (
	"context"
	"sync/atomic"
)

var active atomic.Pointer[chan Packet]

func capture(ctx context.Context, send func(Packet)) {
	ch := make(chan Packet, 3)
	active.Store(&ch)
	defer active.CompareAndSwap(&ch, nil)
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-ch:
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
