package signaling

import (
	"context"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

func (c *Client) pump(ctx context.Context, wire transport, cancel context.CancelFunc) string {
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.write(ctx, wire, cancel)
	}()
	defer func() { cancel(); <-done }()

	return c.read(ctx, wire)
}

func (c *Client) read(attempt context.Context, wire transport) string {
	link, socket, flow, notify := wire.link, wire.socket, wire.flow, wire.notify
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

		message, failure := c.forward(attempt, packet{wire: wire, owner: &owner, payload: payload})
		if failure != "" {
			return failure
		}

		if message != "" {
			notify("message", message)
		}
	}

	return reasonFailed
}

type packet struct {
	wire    transport
	owner   *Owner
	payload []byte
}

func (c *Client) forward(ctx context.Context, msg packet) (string, string) {
	wire := msg.wire
	if wire.link.host {
		return c.incoming(ctx, wire.link, wire.socket, wire.flow, msg.payload)
	}

	return msg.owner.receive(ctx, c, wire.link, wire.socket, wire.flow, msg.payload)
}

func (c *Client) write(ctx context.Context, wire transport, cancel context.CancelFunc) {
	link, socket, flow, notify := wire.link, wire.socket, wire.flow, wire.notify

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
