package signaling

import (
	"context"
	"errors"
	"strings"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

type negotiation struct {
	dialTarget
	open   func(string) error
	notify func(string, string)
}

func (c *Client) exchangeLoop(ctx context.Context, request negotiation) string {
	link, reason := request.link, reasonFailed
	flow := session.New(strings.HasPrefix(request.path, "/v2/host/"))
	canRenew := request.key != ""

	for ctx.Err() == nil {
		if failure := c.authenticate(ctx, &request); failure != "" {
			return failure
		}

		reason = c.exchange(ctx, request, flow)
		if reason == reasonLogin && canRenew {
			if err := c.retryLogin(&request); err != nil {
				return reasonStorage
			}

			canRenew = false
			continue
		}

		// 画面に渡す前の失敗は、古い要求を再送せず、新しい受付で次の相手を待つ。
		if link.request == checkingRequest && link.expected == nil && (reason == reasonInvalid || reason == reasonFailed) {
			link.request = noRequest
			flow = session.New(true)
			reason = reasonFailed
		}

		if !c.waitRetry(ctx, retryAttempt{link: link, flow: flow, reason: reason, notify: request.notify}) {
			return reason
		}

		canRenew = true
	}

	return reason
}

func (c *Client) authenticate(ctx context.Context, request *negotiation) string {
	if request.link.receiver != nil || request.key != "" {
		return ""
	}

	request.notify(reasonLogin, "")

	result, err := c.login(ctx, c.origin, request.open)
	if err != nil || ctx.Err() != nil {
		return reasonLogin
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.active == request.link {
		key := result.record
		if c.store == nil {
			key = result.token
		}

		if err = c.save(key); err != nil {
			return reasonStorage
		}
	}

	request.key = result.token

	return ""
}

type transport struct {
	link   *connection
	socket *websocket.Conn
	flow   *session.Exchange
	notify func(string, string)
}

func (c *Client) exchange(ctx context.Context, request negotiation, flow *session.Exchange) string {
	socket, reason := c.dial(ctx, request.dialTarget)
	if socket == nil {
		return reason
	}

	defer func() { _ = socket.CloseNow() }()
	socket.SetReadLimit(messageLimit)
	wire := transport{link: request.link, socket: socket, flow: flow, notify: request.notify}
	attempt, cancel := context.WithCancel(ctx)
	defer cancel()
	request.notify("open", "")

	if request.link.host {
		ready, failure := c.register(attempt, wire, request.path)
		if failure != "" {
			return failure
		}

		defer request.link.release(&c.mu, c.CancelPending)
		request.notify("message", ready)
	}

	return c.pump(attempt, wire, cancel)
}

func closeReason(err error) string {
	var end websocket.CloseError
	if errors.As(err, &end) && end.Reason != "" && end.Reason != reasonLogin {
		return end.Reason
	}

	return reasonFailed
}

func (c *Client) retryLogin(request *negotiation) error {
	next, err := c.restoreLogin()
	if err != nil {
		return err
	}

	if next == request.key {
		next = ""
	}

	request.key = next

	return nil
}
