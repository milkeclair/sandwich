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
	mu       sync.Mutex
	id       string
	cancel   context.CancelFunc
	messages chan message
	stopped  bool
	lease    *time.Timer
	halt     string
}
type message struct{ Kind, ID, SDP string }

const (
	leaseDuration  = session.LeaseDuration
	signalBuffer   = 8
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

// Stop はアプリ終了時に次の受け付けも停止します。
func (s *Session) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	if s.cancel != nil {
		s.cancel()
	}
}

// Receive は端末内の承認と接続応答をセッションIDで振り分けます。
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
		s.id, s.cancel, s.messages = msg.ID, cancel, make(chan message, signalBuffer)
		go s.run(ctx, cancel, msg.ID, s.messages, reply)
		return
	}
	if s.cancel == nil || s.id != msg.ID {
		return
	}
	if msg.Kind == "stop" {
		s.cancel()
		return
	}
	if msg.Kind != "answer" {
		return
	}
	if s.lease == nil {
		sessionID := s.id
		s.lease = time.AfterFunc(leaseDuration, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.id == sessionID && s.cancel != nil && s.halt == "" {
				s.halt = "expired"
				s.cancel()
			}
		})
	}
	select {
	case s.messages <- msg:
	default:
		s.cancel()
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

func (s *Session) run(ctx context.Context, cancel context.CancelFunc, sessionID string, messages <-chan message, reply func(string)) {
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
	if reason = negotiate(ctx, conn, opened, messages, notify); reason != "" {
		return
	}
	if failure := desk.activate(ctx, screens); failure != "" {
		reason = failure
		return
	}
	reason = serve(ctx, cancel, sessionID, sound, channel, incoming, screens, notify, video, desk)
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
