package signaling

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/session"
)

func (link *connection) limited(res *http.Response) string {
	if link.receiver == nil {
		return "limited"
	}
	// 仲介先は同じ回線の要求を60秒単位で制限する。
	delay := time.Minute
	value := res.Header.Get("Retry-After")
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		delay = max(delay, time.Duration(seconds)*time.Second)
	} else if until, err := http.ParseTime(value); err == nil {
		delay = max(delay, until.Sub(time.Now().Truncate(time.Second)))
	}
	link.retryAfter = delay
	return "limited"
}

func (c *Client) waitRetry(ctx context.Context, link *connection, flow *session.Exchange, reason string, notify func(string, string)) bool {
	limited := reason == "limited" && link.retryAfter > 0
	if ctx.Err() != nil || (!limited && reason != "failed" && reason != "busy") {
		return false
	}
	delay := flow.Retry()
	if delay == 0 {
		return false
	}
	var online chan struct{}
	if limited {
		// 回線が戻っても仲介先の制限は解除されない。
		delay = link.retryAfter
		link.retryAfter = 0
	} else {
		online = make(chan struct{})
	}
	c.mu.Lock()
	link.online = online
	c.status(link.startup, "starting")
	c.mu.Unlock()
	notify("retry", strconv.Itoa(int(delay/time.Second)))
	select {
	case <-ctx.Done():
		return false
	case <-online:
	case <-time.After(delay):
	}
	return true
}
