package signaling

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

func (c *Client) exchangeLoop(ctx context.Context, link *connection, path, key string, open func(string) error, notify func(string, string)) string {
	reason := reasonFailed
	flow := session.New(strings.HasPrefix(path, "/v2/host/"))

	canRenew := key != ""
	for ctx.Err() == nil {
		if link.receiver == nil && key == "" {
			notify(reasonLogin, "")
			var err error

			key, err = c.login(ctx, c.origin, open)
			if err != nil || ctx.Err() != nil {
				return reasonLogin
			}

			c.mu.Lock()
			if c.active == link {
				err = c.save(key)
			}

			c.mu.Unlock()

			if err != nil {
				return reasonStorage
			}
		}

		reason = c.exchange(ctx, link, path, key, flow, notify)
		if reason == reasonLogin && canRenew {
			key = ""
			canRenew = false
			continue
		}

		// 画面に渡す前の失敗は、古い要求を再送せず、新しい受付で次の相手を待つ。
		if link.request == checkingRequest && link.expected == nil && (reason == reasonInvalid || reason == reasonFailed) {
			link.request = noRequest
			flow = session.New(true)
			reason = reasonFailed
		}

		if !c.waitRetry(ctx, link, flow, reason, notify) {
			return reason
		}

		canRenew = true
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

	if !link.host {
		link.notify = notify
	}

	waiting := link.host
	for attempt.Err() == nil {
		kind, payload, err := readFrame(attempt, socket, waiting)
		waiting = false

		if err != nil {
			return closeReason(err)
		}

		if kind != websocket.MessageText || !flow.Receive(payload) {
			return reasonInvalid
		}

		if session.IsLease(payload) {
			c.renew(link, notify)
			continue
		}

		var message, failure string
		if link.host {
			message, failure = c.incoming(attempt, link, socket, flow, payload)
		} else {
			message, failure = owner.receive(attempt, c, link, socket, flow, payload)
		}

		if failure != "" {
			return failure
		}

		if message != "" {
			notify("message", message)
		}
	}

	return reasonFailed
}

func (c *Client) write(ctx context.Context, link *connection, socket *websocket.Conn, flow *session.Exchange, cancel context.CancelFunc, notify func(string, string)) {
	for {
		select {
		case <-ctx.Done():
			return
		case payload := <-link.out:
			if !flow.Send(payload) {
				cancel()

				return
			}

			if !link.host && session.IsAnswer(payload) {
				c.renew(link, notify)
			}

			if socket.Write(ctx, websocket.MessageText, []byte(payload)) != nil {
				cancel()

				return
			}
		}
	}
}

func (c *Client) dial(ctx context.Context, link *connection, path, key string) (*websocket.Conn, string) {
	reason := reasonFailed
	origin := strings.TrimSuffix(c.origin, "/")
	headers := http.Header{"Origin": {origin}}
	dial, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()

	if link.receiver != nil {
		if failure := c.resume(dial, link, headers); failure != "" {
			return nil, failure
		}

		path = resumePath
	} else {
		headers.Set("Cookie", "CF_Authorization="+key)
	}

	// coder/websocket が応答を閉じ、101以外では診断用のコピーを返す。
	socket, response, err := websocket.Dial(dial, "wss://"+strings.TrimPrefix(origin, "https://")+path, &websocket.DialOptions{HTTPHeader: headers, HTTPClient: &http.Client{CheckRedirect: client.CheckRedirect, Transport: c.transport}}) //nolint:bodyclose // 接続後のストリームはwsが所有する。
	c.mu.Lock()
	if c.active == link {
		if response != nil {
			switch response.StatusCode {
			case http.StatusConflict:
				reason = reasonBusy
			case http.StatusNotFound:
				reason = reasonUnavailable
			case http.StatusTooManyRequests:
				reason = link.limited(response)
			}
		}

		if response != nil && (response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden || response.StatusCode/100 == 3) {
			reason = reasonDenied
			if link.receiver == nil && loginRequired(response) {
				reason = reasonLogin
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
	if errors.As(err, &end) && end.Reason != "" && end.Reason != reasonLogin {
		return end.Reason
	}

	return reasonFailed
}
