package signaling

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
	c.Start(local, func(data string) { notify("host", data) })
}

func (c *Client) release(link *connection) {
	c.mu.Lock()
	link.notify = nil
	c.mu.Unlock()
	if c.CancelPending != nil {
		c.CancelPending(link.nonce)
	}
}
