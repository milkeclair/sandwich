package signaling

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

// startup は画面と接続するまでの受付状況を保持する。path は Client.mu で保護する。
type startup struct {
	cancel  context.CancelFunc
	path    string
	ready   func()
	mu      sync.Mutex
	pending []event
	id      string
	reply   func(string)
}

// AfterLookup は画面の端末読込を受信登録の確認後に一度だけ通知する。
// 呼び出し先は画面への通知だけを行い、Client を呼び戻さない。
func (c *Client) AfterLookup(ready func()) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.paused {
		return
	}

	if start := c.startup; start != nil && start.path == "" {
		start.ready = ready

		return
	}

	ready()
}

// Listen は通常起動時に受信登録済みの端末だけで受付を先に始める。
func (c *Client) Listen() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.startListening()
}

// 画面の参加や受信停止との順序を保つため、呼び出し元が c.mu を保持する。
func (c *Client) startListening() {
	ctx, start := c.reserve()
	if start != nil {
		go c.listen(ctx, start, 0)
	}
}

// Resume はOSログイン時に登録を確認し、通常画面を開く前に受付を開始する。
func (c *Client) Resume() bool {
	c.mu.Lock()
	ctx, start := c.reserve()
	c.mu.Unlock()

	if start == nil {
		return false
	}

	// ログイン時は画面から待機を取り消せない。受付自体には準備の期限を引き継がない。
	return c.listen(ctx, start, time.Minute)
}

func (c *Client) reserve() (context.Context, *startup) {
	if c.paused || c.active != nil || c.viewing != nil || c.startup != nil || c.Receiver == nil {
		return context.Background(), nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	start := &startup{cancel: cancel}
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

	receiver, err := c.Receiver(lookup)
	// サービスの起動順だけを待つ。鍵の欠落や利用拒否で確認画面を繰り返さない。
	flow := session.New(true)

	for errors.Is(err, keystore.ErrUnavailable) {
		select {
		case <-lookup.Done():
			err = lookup.Err()
		case <-time.After(flow.Retry()):
			receiver, err = c.Receiver(lookup)
		}
	}

	c.mu.Lock()
	if c.startup != start {
		c.mu.Unlock()

		return false
	}

	if start.ready != nil {
		start.ready()
		start.ready = nil
	}

	if lookup.Err() != nil || err != nil || receiver == nil || receiver.Sign == nil {
		c.status(start, "idle")
		c.cancelStartup()
		c.mu.Unlock()

		return false
	}

	if _, err = receiver.Device.PublicKey(); err != nil {
		c.status(start, "idle")
		c.cancelStartup()
		c.mu.Unlock()

		return false
	}

	start.path = "/v2/host/" + receiver.Device.ID
	link := &connection{host: true, receiver: receiver, startup: start, cancel: start.cancel, out: make(chan string, queueSize)}
	c.active = link
	c.mu.Unlock()
	go c.run(ctx, link, start.path, "", nil, nil)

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

func (s *startup) notify(kind, payload string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg := event{Kind: kind, Data: payload}
	if s.reply != nil {
		s.send(msg)

		return
	}

	// 次の試行や切断後に、以前の受付や期限切れの着信を画面に復元しない。
	switch kind {
	case "open", "retry", closeType:
		s.pending = nil
	}

	s.pending = append(s.pending, msg)
}

func (s *startup) attach(id string, reply func(string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.id = id

	s.reply = reply
	for _, msg := range s.pending {
		s.send(msg)
	}

	s.pending = nil
}

func (s *startup) send(msg event) {
	msg.ID = s.id
	payload, _ := json.Marshal(msg)
	s.reply(string(payload))
}

// 仲介通信だけが先に終わった場合、画面は共有開始と切断の両方を順に受け取る。
func (s *startup) keepSharing(reason string) bool {
	if reason != reasonEnded && reason != reasonFailed && reason != reasonUnavailable {
		return false
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started() {
		return false
	}

	s.pending = append(s.pending, event{Kind: closeType, Data: reason})

	return true
}

func (s *startup) sharing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.started()
}

func (s *startup) started() bool {
	return slices.ContainsFunc(s.pending, func(msg event) bool { return msg.Kind == "starting" })
}
