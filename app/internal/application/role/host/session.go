package host

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/clipboard"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/portal"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

type captureSource struct {
	restore portal.Restore
	screens func() capture.Layout
	video   source
}

type desktop struct {
	disconnect func()
	captureSource
	local string
	gate  *input.Gate
	close func()
}

type sharingEvents struct {
	Sharing   func(string)
	Displayed func(string)
}

type negotiation struct {
	Offer    func(string, string) bool
	Register func(context.Context, string) error
	Handoff  func(context.Context, string) error
}

type hooks struct {
	sharingEvents
	negotiation
	Clipboard      clipboard.Port
	Restore        portal.Restore
	Administrative func(context.Context, string, *input.Gate) *consoleagent.ShareConsent
}

type lifetime struct {
	mu      sync.Mutex
	id      string
	cancel  context.CancelFunc
	answer  chan string
	stopped bool
	lease   *time.Timer
	halt    string
}

// Session は同時に1件だけ受け付けるホスト側の接続です。
type Session struct {
	localMoves atomic.Bool
	hooks
	lifetime
}
type message struct {
	Kind, ID string
	Enabled  bool
}

const (
	leaseDuration  = session.LeaseDuration
	inputBuffer    = 128
	connectTimeout = 30 * time.Second
	stopTimeout    = 500 * time.Millisecond
	maxBuffer      = 65536
	chunkSize      = 16384
)

// Busy は接続の後処理が完了するまで登録変更を禁止します。
func (s *Session) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.cancel != nil
}

func (s *Session) finish(cancel context.CancelFunc, result string) string {
	cancel()
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.lease != nil {
		s.lease.Stop()
		s.lease = nil
	}

	s.localMoves.Store(false)
	s.cancel = nil
	// 仲介先の切断通知より先に共有が終わっても、通常終了として受付を再開させない。
	if s.halt != "" {
		result = s.halt
		s.halt = ""
	}

	return result
}

func (s *Session) run(ctx context.Context, call sharing) {
	result := ending{kind: eventEnd, reason: "接続を終了しました。"}
	defer func() { call.notify(s.finish(call.cancel, result.kind), result.reason) }()

	desk := &desktop{disconnect: func() { s.Disconnect(call.local) }, restore: s.Restore, local: call.local, screens: platform.Screens, gate: input.New(), close: func() {}}
	if failure := desk.open(ctx); failure != "" {
		result.reason = failure

		return
	}

	defer func() { desk.close() }()

	screens := desk.screens()
	if len(screens) == 0 {
		result.reason = "モニターを取得できません。"

		return
	}

	result = s.connect(ctx, call, display{desk: desk, screens: screens})
}

func report(id string, reply func(string)) func(string, string) {
	return func(kind, value string) {
		raw, _ := json.Marshal(map[string]string{"id": id, "kind": kind, "value": value})
		reply(string(raw))
	}
}

// Renew は仲介先が両端の登録を確認したときだけ共有期限を延ばします。
func (s *Session) Renew(valid bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !valid && s.cancel != nil {
		s.halt = "revoked"
		s.cancel()

		return
	}

	if s.lease != nil {
		s.lease.Reset(leaseDuration)
	}
}

func (s *Session) activate(ctx context.Context, local string, notify func(string, string)) string {
	if s.Register == nil || s.Register(ctx, local) != nil {
		const reason = "端末を登録できません。"
		notify("blocked", reason)

		return reason
	}

	if ctx.Err() != nil {
		return end
	}

	if s.Sharing != nil {
		s.Sharing(local)
	}

	notify("sharing", "")

	return ""
}
