package signaling

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

func (c *Client) connect(cmd command, open func(string) error, reply func(string)) {
	c.mu.Lock()

	host := strings.HasPrefix(cmd.Path, "/v2/host/")
	if c.paused && host {
		c.mu.Unlock()
		raw, _ := json.Marshal(event{cmd.ID, closeType, "paused"})
		reply(string(raw))

		return
	}

	if start := c.startup; start != nil && start.path == cmd.Path && cmd.Data == "" && cmd.Expected == nil {
		c.startup = nil
		if c.active != nil {
			c.active.id = cmd.ID
		}

		c.mu.Unlock()
		start.attach(cmd.ID, reply)

		return
	}

	defer c.mu.Unlock()
	c.cancelStartup()
	c.stopViewing()

	if c.active != nil {
		c.active.cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	s := &connection{nonce: cmd.Local, expected: cmd.Expected, desktopOnly: cmd.DesktopOnly, name: cmd.Name, host: host, verify: host && cmd.Data == "verify", id: cmd.ID, cancel: cancel, out: make(chan string, queueSize)}
	c.enrollment = ""
	c.active = s
	go c.run(ctx, s, cmd.Path, "", open, reply)
}

func (c *Client) run(ctx context.Context, link *connection, path, key string, open func(string) error, reply func(string)) {
	notify := func(kind, payload string) {
		if link.startup != nil {
			link.startup.notify(kind, payload)

			return
		}

		encoded, _ := json.Marshal(event{link.id, kind, payload})
		reply(string(encoded))
	}
	reason := reasonFailed
	defer func() {
		c.finish(link, reason, notify)
	}()

	if err := c.prepare(ctx, link, path); err != nil {
		reason = reasonStorage
		if errors.Is(err, ErrInUse) {
			reason = "in_use"
		}

		return
	}

	if link.receiver == nil && key == "" {
		c.mu.Lock()
		var err error
		key, err = c.restore()
		c.mu.Unlock()

		if err != nil {
			reason = reasonStorage

			return
		}
	}

	reason = c.exchangeLoop(ctx, link, path, key, open, notify)
}
