package signaling

// Busy は本人確認を含む仲介先への接続中に true を返します。
func (c *Client) Busy() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.active != nil
}

// ClaimEnrollment は未登録通知の後の一度だけ、登録操作を受け付ける。
func (c *Client) ClaimEnrollment(action string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.active != nil || c.enrollment == "" || c.enrollment != action {
		return false
	}

	c.enrollment = ""

	return true
}

// SetPaused は受信待機の再試行だけを終了し、操作側からの発信は維持する。
func (c *Client) SetPaused(paused bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.paused = paused
	if paused {
		c.status(c.startup, "idle")
		c.cancelStartup()
	}

	if paused && c.active != nil && c.active.host {
		c.active.cancel()
		c.active = nil
	}
}

func (link *connection) purpose() string {
	if link.host {
		return "enroll-host"
	}

	return "enroll"
}

type ending struct {
	reason string
	notify func(string, string)
}

func (c *Client) finish(link *connection, end ending) {
	reason, notify := end.reason, end.notify
	link.cancel()
	c.mu.Lock()
	if c.active != link {
		c.mu.Unlock()
		notify(closeType, reason)

		return
	}

	c.detach(link, reason)

	if c.startup == nil || c.startup != link.startup {
		c.mu.Unlock()
		notify(closeType, reason)

		return
	}

	defer c.mu.Unlock()

	c.afterRequest(link, reason)
}

func (c *Client) detach(link *connection, reason string) {
	c.active = nil
	if c.viewing == link && reason != reasonFailed && reason != reasonEnded && reason != reasonUnavailable {
		c.stopViewing()
	}

	switch reason {
	case "unregistered":
		if link.receiver == nil {
			c.enrollment = link.purpose()
		}
	case "revoked":
		if c.Registration != nil {
			c.Registration(false)
		}
	case "viewer_revoked":
		if c.ViewerRevoked != nil {
			c.ViewerRevoked()
		}
	}
}

func (c *Client) afterRequest(link *connection, reason string) {
	if c.startup.keepSharing(reason) {
		return
	}

	// 画面が古い着信を読み出す前に、次の受付か終了通知に切り替える。
	ended := reason == "timeout" || reason == reasonEnded
	// 着信前の仕様不一致で再試行を繰り返したり、進行中の共有と受付を重ねたりしない。
	invalidRequest := reason == reasonInvalid && !link.startup.sharing()
	if link.request == deliveredRequest && (ended || requestEnded(reason) || invalidRequest) {
		c.cancelStartup()
		link.startup.restart()

		return
	}

	c.status(link.startup, "idle")

	if ended {
		c.cancelStartup()
	} else {
		c.startup.notify(closeType, reason)
	}
}

func requestEnded(reason string) bool {
	return reason == reasonFailed || reason == reasonApproval || reason == "screen_unavailable" || reason == "viewer_revoked"
}
