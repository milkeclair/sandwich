package host

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/session"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type desktop struct {
	screens func() capture.Layout
	gate    *input.Gate
	video   source
	close   func()
}

// Session は同時に1件だけ受け付けるホスト側の接続です。
type Session struct {
	Offer    func(string, string) bool
	Register func(context.Context, string) error
	mu       sync.Mutex
	id       string
	cancel   context.CancelFunc
	answer   chan string
	stopped  bool
	lease    *time.Timer
	halt     string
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

// Receive は端末内の承認と停止をセッションIDで振り分けます。
func (s *Session) Receive(raw string, start func(string) bool, reply func(string)) {
	var msg message
	if len(raw) > 55000 || json.Unmarshal([]byte(raw), &msg) != nil || len(msg.ID) != 36 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	if msg.Kind == "allow" && s.cancel == nil {
		if start == nil || !start(msg.ID) {
			report(msg.ID, reply)("end", "接続の許可を確認できません。")
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		s.id, s.cancel, s.answer = msg.ID, cancel, make(chan string, 1)
		go s.run(ctx, cancel, msg.ID, s.answer, reply)
		return
	}
	if s.cancel == nil || s.id != msg.ID {
		return
	}
	if msg.Kind == "stop" {
		s.interrupt()
	}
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
	result, reason := "end", "接続を終了しました。"
	defer func() {
		notify(s.finish(cancel, result), reason)
	}()
	desk := desktop{screens: platform.Screens, gate: input.New(), close: func() {}}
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
	conn, err := peer.New()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	video, err := attach(conn, len(screens))
	if err != nil {
		return
	}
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
	if failure := desk.activate(ctx, screens); failure != "" {
		reason = failure
		return
	}
	reason = s.serve(ctx, cancel, sessionID, sound, channel, incoming, screens, notify, video, desk)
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

func (s *Session) activate(ctx context.Context, id string, notify func(string, string)) string {
	if s.Register == nil || s.Register(ctx, id) != nil {
		const reason = "端末を登録できません。"
		notify("blocked", reason)
		return reason
	}
	if ctx.Err() != nil {
		return end
	}
	notify("active", "")
	return ""
}
