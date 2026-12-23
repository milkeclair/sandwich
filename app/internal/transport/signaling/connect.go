package signaling

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

func (c *Client) connect(cmd command, window Window) {
	c.mu.Lock()

	host := strings.HasPrefix(cmd.Path, "/v2/host/")
	if c.paused && host {
		c.mu.Unlock()
		raw, _ := json.Marshal(event{cmd.ID, closeType, "paused"})
		window.Reply(string(raw))

		return
	}

	if start := c.startup; start != nil && start.path == cmd.Path && cmd.Data == "" && cmd.Expected == nil {
		c.startup = nil
		if c.active != nil {
			c.active.id = cmd.ID
		}

		c.mu.Unlock()
		start.attach(cmd.ID, window.Reply)

		return
	}

	defer c.mu.Unlock()
	c.replace(cmd, window)
}

func (c *Client) replace(cmd command, window Window) {
	host := strings.HasPrefix(cmd.Path, "/v2/host/")
	c.cancelStartup()
	c.stopViewing()

	if c.active != nil {
		c.active.cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	s := &connection{nonce: cmd.Local, expected: cmd.Expected, desktopOnly: cmd.DesktopOnly, name: cmd.Name, host: host, verify: host && cmd.Data == "verify", id: cmd.ID, cancel: cancel, out: make(chan string, queueSize)}
	c.enrollment = ""
	c.active = s
	go c.run(ctx, opening{link: s, path: cmd.Path, Window: window})
}

type opening struct {
	dialTarget
	Window
}

func (c *Client) run(ctx context.Context, start opening) {
	link, path, key := start.link, start.path, start.key
	notify := start.notify
	reason := reasonFailed
	defer func() {
		c.finish(link, ending{reason: reason, notify: notify})
	}()

	if err := c.prepare(ctx, start.dialTarget); err != nil {
		reason = reasonStorage
		if errors.Is(err, ErrInUse) {
			reason = "in_use"
		}

		return
	}

	if link.receiver == nil && key == "" {
		var err error

		key, err = c.restoreLogin()
		if err != nil {
			reason = reasonStorage

			return
		}
	}

	reason = c.exchangeLoop(ctx, negotiation{link: link, path: path, key: key, open: start.Open, notify: notify})
}

func (start opening) notify(kind, payload string) {
	link := start.link

	if link.startup != nil {
		link.startup.notify(kind, payload)

		return
	}

	encoded, _ := json.Marshal(event{link.id, kind, payload})
	start.Reply(string(encoded))
}

func (c *Client) restoreLogin() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.restore()
}
