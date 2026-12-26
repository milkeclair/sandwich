package signaling

import (
	"context"
	"errors"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

// startup は画面と接続するまでの受付状況を保持する。path は Client.mu で保護する。
type startup struct {
	cancel  context.CancelFunc
	path    string
	ready   func(bool)
	restart func()
	pendingEvents
}

// AfterLookup は受信登録の照合後、画面に引き継ぐ受付があるか一度だけ通知する。
// 呼び出し先は画面への通知だけを行い、Client を呼び戻さない。
func (c *Client) AfterLookup(ready func(bool)) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.paused {
		return
	}

	if start := c.startup; start != nil && start.path == "" {
		start.ready = ready

		return
	}

	ready(c.startup != nil)
}

// Listen は通常起動時に受信登録済みの端末だけで受付を先に始める。
func (c *Client) Listen(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.startListening(ctx)
}

// 画面の参加や受信停止との順序を保つため、呼び出し元が c.mu を保持する。
func (c *Client) startListening(parent context.Context) {
	ctx, start := c.reserve(parent)
	if start != nil {
		go c.listen(ctx, start, 0)
	}
}

// Resume はOSログイン時に登録を確認し、通常画面を開く前に受付を開始する。
func (c *Client) Resume() bool {
	c.mu.Lock()
	ctx, start := c.reserve(context.Background())
	c.mu.Unlock()

	if start == nil {
		return false
	}

	// ログイン時は画面から待機を取り消せない。受付自体には準備の期限を引き継がない。
	return c.listen(ctx, start, session.LoginTimeout)
}

func (c *Client) reserve(parent context.Context) (context.Context, *startup) {
	if parent.Err() != nil || c.paused || c.active != nil || c.viewing != nil || c.startup != nil || c.Receiver == nil {
		return parent, nil
	}

	ctx, cancel := context.WithCancel(parent)
	// 受付をやり直すときは、終了した着信のキャンセルを引き継がず、サービスの停止には従う。
	start := &startup{cancel: cancel, restart: func() { c.startListening(parent) }}
	c.startup = start
	c.status(start, "starting")

	return ctx, start
}

func (c *Client) listen(ctx context.Context, start *startup, timeout time.Duration) bool {
	lookup := ctx

	if timeout > 0 {
		var cancel context.CancelFunc
		lookup, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	receiver, err := c.lookup(lookup, timeout > 0)
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.startup != start {
		return false
	}

	defer start.signalReady()

	if lookup.Err() != nil || err != nil || !receiver.valid() {
		c.status(start, "idle")
		c.cancelStartup()

		return false
	}

	start.path = "/v2/host/" + receiver.Device.ID
	link := &connection{host: true, receiver: receiver, startup: start, cancel: start.cancel, out: make(chan string, queueSize)}
	c.active = link
	go c.run(ctx, opening{link: link, path: start.path})

	return true
}

// 画面への引き継ぎと停止の後は、前の受付から届いた通知を無視する。
// 呼び出し元がClient.muを保持する。
func (c *Client) status(start *startup, mode string) {
	if start != nil && c.startup == start && c.StartupStatus != nil {
		c.StartupStatus(mode)
	}
}

func (c *Client) cancelStartup() {
	if c.startup != nil {
		c.startup.cancel()
		c.startup = nil
	}
}

func (c *Client) lookup(lookup context.Context, login bool) (*Receiver, error) {
	receiver, err := c.Receiver(lookup)
	// サービスの起動順だけを待つ。鍵の欠落や利用拒否で確認画面を繰り返さない。
	flow := session.New(true)

	const maxInterval = 4 * time.Second
	_, limited := lookup.Deadline()

	// ログイン時は復旧用の受付が終了するまで同じ準備期限を使い、毎回登録と停止状態を読み直す。
	for errors.Is(err, keystore.ErrUnavailable) || (login && limited && errors.Is(err, ErrHandoff)) {
		delay := flow.Retry()
		// ログイン時は1分で終了する。通信と同じ間隔だと31秒以降に起動した鍵保管庫を見落とす。
		if limited {
			delay = min(delay, maxInterval)
		}

		select {
		case <-lookup.Done():
			err = lookup.Err()
		case <-time.After(delay):
			receiver, err = c.Receiver(lookup)
		}
	}

	return receiver, err
}

func (r *Receiver) valid() bool {
	if r == nil || r.Sign == nil {
		return false
	}

	_, err := r.Device.PublicKey()

	return err == nil
}

func (s *startup) signalReady() {
	if s.ready != nil {
		s.ready(s.path != "")
		s.ready = nil
	}
}
