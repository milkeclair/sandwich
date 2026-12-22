package signaling

import "encoding/json"

// Begin は同じ受付の画面へ準備開始を通知してから、共有処理に制御を渡す。
func (c *Client) Begin(local string) {
	c.mu.Lock()
	link := c.active
	if c.Start == nil || c.paused || link == nil || !link.host || local == "" || link.nonce != local || link.notify == nil {
		c.mu.Unlock()
		return
	}
	notify := link.notify
	link.notify = nil
	c.mu.Unlock()
	notify("starting", local)
	c.Start(local, func(data string) {
		if link.startup != nil && c.complete(link, data) {
			return
		}
		notify("host", data)
	})
}

func (c *Client) release(link *connection) {
	c.mu.Lock()
	link.notify = nil
	c.mu.Unlock()
	if c.CancelPending != nil {
		c.CancelPending(link.nonce)
	}
}

// 画面が参加した後は、同じ終了通知で二重に受付を開始しない。
func (c *Client) complete(link *connection, data string) bool {
	var msg struct{ ID, Kind string }
	if json.Unmarshal([]byte(data), &msg) != nil || msg.ID != link.nonce {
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
	c.startListening()
	return true
}
