package signaling

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/session"
)

func (c *Client) renew(link *connection, notify func(string, string)) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.active != link || link.expired {
		return
	}

	if link.host {
		if c.Registration != nil {
			c.Registration(true)
		}

		return
	}

	// 仲介通信が切れても端末間の映像が続くため、期限は接続の後処理と別に保持する。
	if c.viewing == link {
		link.lease.Stop()
	} else {
		c.stopViewing()
		c.viewing = link
	}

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

		c.viewing.expired = true
		if c.viewing.endView != nil {
			c.viewing.endView()
			c.viewing.endView = nil
		}

		c.viewing = nil
	}
}

// WatchViewer は応答済みの接続に復旧処理の停止先を一度だけ登録する。
func (c *Client) WatchViewer(nonce string, cancel context.CancelFunc) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	link := c.viewing
	if link == nil || link != c.active || nonce == "" || link.nonce != nonce || cancel == nil || link.endView != nil {
		return false
	}

	link.endView = cancel

	return true
}
