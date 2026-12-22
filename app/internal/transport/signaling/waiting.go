package signaling

import (
	"context"
	"time"

	"github.com/coder/websocket"
)

const (
	checkInterval = 45 * time.Second
	pongTimeout   = 15 * time.Second
)

// 着信とタイムアウトが重なっても、後続の接続交渉にはキャンセルを伝えない。
func readFrame(ctx context.Context, socket *websocket.Conn, waiting bool) (websocket.MessageType, []byte, error) {
	if !waiting {
		return socket.Read(ctx)
	}

	wait, cancel := context.WithCancel(ctx)
	defer cancel()
	arrived := make(chan struct{})
	defer close(arrived)
	go watch(ctx, heartbeat{ping: socket.Ping, arrived: arrived, cancel: cancel})

	return socket.Read(wait)
}

type heartbeat struct {
	ping    func(context.Context) error
	arrived <-chan struct{}
	cancel  context.CancelFunc
}

// OSが切断を通知しない場合にも、待受だけを新しい接続に切り替える。
func watch(ctx context.Context, monitor heartbeat) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-monitor.arrived:
			return
		case <-ticker.C:
			if !responsive(ctx, monitor.ping) {
				select {
				case <-monitor.arrived:
				default:
					monitor.cancel()
				}

				return
			}
		}
	}
}

func responsive(ctx context.Context, ping func(context.Context) error) bool {
	wait, cancel := context.WithTimeout(ctx, pongTimeout)
	defer cancel()

	return ping(wait) == nil
}
