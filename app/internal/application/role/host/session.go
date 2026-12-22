package host

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/portal"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

type captureSource struct {
	restore portal.Restore
	screens func() capture.Layout
	video   source
}

type desktop struct {
	captureSource
	local string
	gate  *input.Gate
	close func()
}

type hooks struct {
	Restore   portal.Restore
	Sharing   func(string)
	Displayed func(string)
	Offer     func(string, string) bool
	Register  func(context.Context, string) error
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
	hooks
	lifetime
}
type message struct{ Kind, ID string }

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

	s.cancel = nil
	// 仲介先の切断通知より先に共有が終わっても、通常終了として受付を再開させない。
	if s.halt != "" {
		result = s.halt
		s.halt = ""
	}

	return result
}

func (s *Session) run(ctx context.Context, cancel context.CancelFunc, sessionID string, answer <-chan string, reply func(string)) {
	notify := report(sessionID, reply)
	result, reason := eventEnd, "接続を終了しました。"
	defer func() {
		notify(s.finish(cancel, result), reason)
	}()

	desk := desktop{restore: s.Restore, local: sessionID, screens: platform.Screens, gate: input.New(), close: func() {}}
	if failure := desk.open(ctx); failure != "" {
		reason = failure

		return
	}

	defer func() { desk.close() }()

	screens := desk.screens()
	if len(screens) == 0 {
		reason = "モニターを取得できません。"

		return
	}

	conn, estimate, err := peer.NewSender()
	if err != nil {
		return
	}

	defer func() { _ = conn.Close() }()

	video, err := attach(conn, len(screens))
	if err != nil {
		return
	}

	video.rate.estimate = estimate
	if desk.video != nil {
		video.source = desk.video
	}

	defer video.reset()

	sound, channel, err := channels(conn)
	if err != nil {
		return
	}

	ctx, interrupt := context.WithCancelCause(ctx)
	defer interrupt(nil)

	opened, incoming, stopped := listen(conn, channel, interrupt)
	if reason = s.negotiate(ctx, sessionID, conn, opened, answer); reason != "" {
		return
	}

	// 操作経路を開いた後は、画面の準備に失敗した場合も終了を伝えて再試行を止める。
	if reason = desk.activate(ctx, screens); reason == "" {
		reason = s.serve(ctx, cancel, sessionID, sound, channel, incoming, screens, notify, video, desk)
	}

	// 操作経路が先に閉じた場合、PeerConnection はまだ connected のことがある。
	result = s.termination(outcome(context.Cause(ctx), desk.gate.TimedOut()))
	notifyViewer(channel.SendText, result, stopped)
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
