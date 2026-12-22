package signaling

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/application/session"
)

func (c *Client) exchangeLoop(ctx context.Context, link *connection, path, key string, open func(string) error, notify func(string, string)) string {
	reason := "failed"
	flow := session.New(strings.HasPrefix(path, "/v2/host/"))
	canRenew := key != ""
	for ctx.Err() == nil {
		if link.receiver == nil && key == "" {
			notify("login", "")
			var err error
			key, err = c.login(ctx, c.origin, open)
			if err != nil || ctx.Err() != nil {
				return "login"
			}
			c.mu.Lock()
			if c.active == link {
				err = c.save(key)
			}
			c.mu.Unlock()
			if err != nil {
				return "storage"
			}
		}
		reason = c.exchange(ctx, link, path, key, flow, notify)
		if reason == "login" && canRenew {
			key = ""
			canRenew = false
			continue
		}
		// 再起動直後は前の受付が仲介先に残ることがある。発信側は Retry が再送を止める。
		if (reason != "failed" && reason != "busy") || ctx.Err() != nil {
			return reason
		}
		delay := flow.Retry()
		if delay == 0 {
			return reason
		}
		// 受付が成立した後の再接続では、初回ログインで得た認証も更新対象になる。
		canRenew = true
		// 復帰通知を次回に持ち越さないよう、待ち時間ごとに通知先を変える。
		online := make(chan struct{})
		c.mu.Lock()
		link.online = online
		c.status(link.startup, "starting")
		c.mu.Unlock()
		notify("retry", strconv.Itoa(int(delay/time.Second)))
		select {
		case <-ctx.Done():
			return reason
		case <-online:
		case <-time.After(delay):
		}
	}
	return reason
}

func (c *Client) exchange(ctx context.Context, link *connection, path, key string, flow *session.Exchange, notify func(string, string)) string {
	socket, reason := c.dial(ctx, link, path, key)
	if socket == nil {
		return reason
	}
	defer func() { _ = socket.CloseNow() }()
	socket.SetReadLimit(messageLimit)
	attempt, cancel := context.WithCancel(ctx)
	notify("open", "")
	if link.host {
		ready, failure := c.register(attempt, socket, flow, path, link, notify)
		if failure != "" {
			cancel()
			return failure
		}
		defer c.release(link)
		notify("message", ready)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.write(attempt, link, socket, flow, cancel, notify)
	}()
	defer func() { cancel(); <-done }()
	return c.read(attempt, link, socket, flow, notify)
}

func (c *Client) read(attempt context.Context, link *connection, socket *websocket.Conn, flow *session.Exchange, notify func(string, string)) string {
	var owner Owner
	waiting := link.host
	for attempt.Err() == nil {
		kind, data, err := readFrame(attempt, socket, waiting)
		waiting = false
		if err != nil {
			return closeReason(err)
		}
		if kind != websocket.MessageText || !flow.Receive(data) {
			return "invalid"
		}
		if session.IsLease(data) {
			c.renew(link, notify)
			continue
		}
		var message, failure string
		if link.host {
			message, failure = c.incoming(attempt, link, socket, flow, data)
		} else {
			message, failure = owner.receive(attempt, c, link, socket, flow, data)
		}
		if failure != "" {
			return failure
		}
		if message != "" {
			notify("message", message)
		}
	}
	return "failed"
}

func (c *Client) write(ctx context.Context, link *connection, socket *websocket.Conn, flow *session.Exchange, cancel context.CancelFunc, notify func(string, string)) {
	for {
		select {
		case <-ctx.Done():
			return
		case data := <-link.out:
			if !flow.Send(data) {
				cancel()
				return
			}
			if !link.host && session.IsAnswer(data) {
				c.renew(link, notify)
			}
			if socket.Write(ctx, websocket.MessageText, []byte(data)) != nil {
				cancel()
				return
			}
		}
	}
}

func (c *Client) dial(ctx context.Context, link *connection, path, key string) (*websocket.Conn, string) {
	reason := "failed"
	origin := strings.TrimSuffix(c.origin, "/")
	headers := http.Header{"Origin": {origin}}
	dial, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	if link.receiver != nil {
		if failure := c.resume(dial, link.receiver, headers); failure != "" {
			return nil, failure
		}
		path = resumePath
	} else {
		headers.Set("Cookie", "CF_Authorization="+key)
	}
	// coder/websocket が応答を閉じ、101以外では診断用のコピーを返す。
	socket, res, err := websocket.Dial(dial, "wss://"+strings.TrimPrefix(origin, "https://")+path, &websocket.DialOptions{HTTPHeader: headers, HTTPClient: &http.Client{CheckRedirect: client.CheckRedirect, Transport: c.transport}}) //nolint:bodyclose // 接続後のストリームはwsが所有する。
	c.mu.Lock()
	if c.active == link {
		if res != nil {
			switch res.StatusCode {
			case http.StatusConflict:
				reason = "busy"
			case http.StatusNotFound:
				reason = "unavailable"
			case http.StatusTooManyRequests:
				reason = "limited"
			}
		}
		if res != nil && (res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden || res.StatusCode/100 == 3) {
			reason = "denied"
			if link.receiver == nil && loginRequired(res) {
				reason = "login"
			}
		}
	}
	c.mu.Unlock()
	if err != nil {
		return nil, reason
	}
	return socket, reason
}

func closeReason(err error) string {
	var end websocket.CloseError
	if errors.As(err, &end) && end.Reason != "" && end.Reason != "login" {
		return end.Reason
	}
	return "failed"
}
