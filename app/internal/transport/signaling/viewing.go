package signaling

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/session"
)

func (c *Client) renew(link *connection, notify func(string, string)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active != link {
		return
	}
	if link.host {
		if c.Registration != nil {
			c.Registration(true)
		}
		return
	}
	// 仲介通信が切れても端末間の映像が続くため、期限は接続の後処理と別に保持する。
	c.stopViewing()
	c.viewing = link
	var timer *time.Timer
	timer = time.AfterFunc(session.LeaseDuration, func() {
		c.mu.Lock()
		if c.viewing != link || link.lease != timer {
			c.mu.Unlock()
			return
		}
		c.stopViewing()
		c.mu.Unlock()
		notify("close", "expired")
	})
	link.lease = timer
}

func (c *Client) stopViewing() {
	if c.viewing != nil {
		c.viewing.lease.Stop()
		c.viewing.lease = nil
		c.viewing = nil
	}
}
