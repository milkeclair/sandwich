package signaling

import (
	"encoding/json"
	"sync"
)

// Begin は操作側の照合が先に終わり、現地での許可が最後に届いたときに呼ぶ。
func (c *Client) Begin(local string) {
	// OSの応答を待つ間も受信停止を妨げず、確認後に着信の一致を判定する。
	available := c.CanShare == nil || c.CanShare()
	c.begin(local, available)
}

func (c *Client) begin(local string, available bool) {
	c.mu.Lock()

	link := c.active
	if c.paused || link == nil || !link.host || local == "" || link.nonce != local || link.notify == nil {
		c.mu.Unlock()

		return
	}

	if c.Start == nil {
		link.waitPermissions(available)
		c.mu.Unlock()

		return
	}

	notify := link.notify
	link.notify = nil
	c.mu.Unlock()

	if !available {
		select {
		case link.out <- `{"type":"reject","reason":"screen_unavailable"}`:
		default:
			link.cancel()
		}

		return
	}

	notify("starting", local)
	c.Start(local, func(payload string) {
		if link.startup != nil && c.complete(link, payload) {
			return
		}

		notify("host", payload)
	})
}

func (link *connection) release(mu *sync.Mutex, cancel func(string)) {
	mu.Lock()
	link.notify = nil
	mu.Unlock()

	if cancel != nil {
		cancel(link.nonce)
	}
}

// 画面が参加した後は、同じ終了通知で二重に受付を開始しない。
func (c *Client) complete(link *connection, payload string) bool {
	var msg struct{ ID, Kind string }
	if json.Unmarshal([]byte(payload), &msg) != nil || msg.ID != link.nonce {
		return false
	}

	// 確認期限を過ぎた共有は破棄し、新しい受付で登録を再確認する。失効通知では再開しない。
	if msg.Kind != "end" && msg.Kind != "lost" && msg.Kind != "expired" {
		return false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.startup != link.startup || !link.startup.sharing() {
		return false
	}

	if c.active == link {
		c.active = nil
	}

	c.cancelStartup()
	link.startup.restart()

	return true
}

// 旧版の仲介先には未知の通知を送らない。呼び出し側が通信のロックを保持する。
func (link *connection) waitPermissions(available bool) {
	if !link.permissions || !available {
		return
	}

	link.permissions = false

	select {
	case link.out <- `{"type":"permissions"}`:
	default:
		link.cancel()
	}
}
