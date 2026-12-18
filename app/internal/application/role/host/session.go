package host

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/pion/webrtc/v4"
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
}
type message struct{ Kind, ID, SDP string }

const (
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
func (s *Session) Receive(raw string, reply func(string)) {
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
	select {
	case s.messages <- msg:
	default:
		s.cancel()
	}
}

func (s *Session) finish(cancel context.CancelFunc) {
	cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancel = nil
}

func (s *Session) run(ctx context.Context, cancel context.CancelFunc, sessionID string, messages <-chan message, reply func(string)) {
	notify := report(sessionID, reply)
	result, reason := "end", "接続を終了しました。"
	defer func() {
		s.finish(cancel)
		notify(result, reason)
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
	channel, err := conn.CreateDataChannel("desktop", nil)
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
	reason = serve(ctx, cancel, sessionID, conn, channel, incoming, screens, notify, video, desk)
	// 操作経路が先に閉じた場合、PeerConnection はまだ connected のことがある。
	result = outcome(context.Cause(ctx), desk.gate.TimedOut())
	notifyViewer(channel.SendText, result, stopped)
}

func notifyViewer(send func(string) error, result string, stopped <-chan struct{}) {
	if result == "lost" {
		_ = send(`{"lost":true}`)
		return
	}
	if send(`{"stop":true}`) != nil {
		return
	}
	// 送信直後に接続を閉じると、相手が手動切断を通信断と判定して再接続する。
	select {
	case <-stopped:
	case <-time.After(stopTimeout):
	}
}

func outcome(cause error, expired bool) string {
	if expired || errors.Is(cause, io.ErrUnexpectedEOF) {
		return "lost"
	}
	return "end"
}

func negotiate(ctx context.Context, conn *webrtc.PeerConnection, opened <-chan struct{}, messages <-chan message, notify func(string, string)) string {
	offer, err := peer.Offer(ctx, conn)
	if err != nil || offer == nil {
		return end
	}
	notify("offer", offer.SDP)
	return await(ctx, conn, opened, messages)
}

func await(ctx context.Context, conn *webrtc.PeerConnection, opened <-chan struct{}, messages <-chan message) string {
	timeout := time.NewTimer(connectTimeout)
	defer timeout.Stop()
	for {
		select {
		case <-ctx.Done():
			return end
		case <-timeout.C:
			return "直接接続できません。"
		case m := <-messages:
			if m.Kind == "answer" {
				if conn.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: m.SDP}) != nil {
					return end
				}
			}
		case <-opened:
			return ""
		}
	}
}

const end = "操作を終了しました。"

func serve(ctx context.Context, cancel context.CancelFunc, id string, conn *webrtc.PeerConnection, channel *webrtc.DataChannel, incoming <-chan command, screens capture.Layout, notify func(string, string), video *video, desk desktop) string {
	gate := desk.gate
	defer gate.Stop()
	seq := 0
	apply := func(e input.Event) {
		e.ID, e.Seq = id, seq
		seq++
		raw, _ := json.Marshal(e)
		gate.Receive(string(raw), func(reply string) {
			var result struct{ Enabled bool }
			if json.Unmarshal([]byte(reply), &result) != nil || !result.Enabled {
				cancel()
			}
		})
	}
	apply(input.Event{Kind: "allow"})

	if ctx.Err() != nil {
		if reason := gate.BlockReason(); reason != "" {
			// 後片付けの間に操作側が仲介接続を閉じると、最後の通知が届く前に画面が戻る。
			notify("blocked", reason)
			return reason
		}
		return end
	}
	view := selection{Layout: screens, Generation: 1}
	notify("active", "")
	stopAudio := shareAudio(ctx, conn)
	defer stopAudio()
	ticker := time.NewTicker(video.interval)
	defer ticker.Stop()
	frames := output{video: video}
	for {
		select {
		case <-ctx.Done():
			return end
		case cmd := <-incoming:
			if ctx.Err() != nil {
				return end
			}
			if cmd.Kind == "rate" {
				if cmd.Generation == view.Generation && video.setRate(cmd.FPS) {
					ticker.Reset(video.interval)
					frames.last = nil
				}
				continue
			}
			if reason := frames.control(cmd, &view, desk, apply); reason != "" {
				return reason
			}
		case <-ticker.C:
			if reason := frames.draw(ctx, channel, view, desk); reason != "" {
				return reason
			}
		}
	}
}

type output struct {
	video *video
	last  []byte
	sent  time.Time
}

func (f *output) control(cmd command, view *selection, desk desktop, apply func(input.Event)) string {
	screens := view.Layout
	if cmd.Kind == "alive" {
		apply(input.Event{Kind: "alive"})
		return ""
	}
	if cmd.Kind == "select" {
		apply(input.Event{Kind: "reset"})
		if !view.change(cmd) || !slices.Equal(screens, desk.screens()) {
			return end
		}
		f.last = nil
		f.video.reset()
		apply(input.Event{Kind: "focus", Monitor: screens[view.Index].ID})
		return ""
	}
	event, ok := view.event(cmd)
	if !ok {
		return ""
	}
	if event.Kind == "move" || event.Kind == "button" {
		if !slices.Equal(screens, desk.screens()) {
			return "画面構成が変わりました。再接続してください。"
		}
	}
	if event.Kind == "button" && event.Down {
		apply(input.Event{Kind: "move", Monitor: event.Monitor, X: event.X, Y: event.Y})
	}
	apply(event)
	return ""
}

func (f *output) draw(ctx context.Context, channel *webrtc.DataChannel, view selection, desk desktop) string {
	screens := view.Layout
	if !slices.Equal(screens, desk.screens()) {
		return "画面構成が変わりました。再接続してください。"
	}
	if channel.BufferedAmount() > maxBuffer {
		return ""
	}
	f.video.refresh(view.Index)
	data, elapsed := f.video.snapshot(screens[view.Index], f.video.fps)
	if ctx.Err() != nil {
		return end
	}
	if data == nil {
		return "画面取得または映像の圧縮に失敗しました。"
	}
	if len(data) == 0 {
		return ""
	}
	if len(f.video.tracks) > 0 {
		if f.last == nil || time.Since(f.sent) >= time.Second {
			meta, _ := json.Marshal(map[string]any{"codec": f.video.codec, "generation": view.Generation, "screen": view.Index, "count": len(screens), "encode": int(elapsed.Microseconds()), "video": 1, "fps": f.video.fps})
			if channel.SendText(string(meta)) != nil {
				return end
			}
			f.last, f.sent = data, time.Now()
		}
		if f.video.write(view.Index, data) != nil {
			return end
		}
		return ""
	}
	if bytes.Equal(data, f.last) && time.Since(f.sent) < time.Second {
		return ""
	}
	if !sendFrame(ctx, channel, view, data, elapsed) {
		return end
	}
	f.last, f.sent = data, time.Now()
	return ""
}

func sendFrame(ctx context.Context, channel *webrtc.DataChannel, s selection, data []byte, elapsed time.Duration) bool {
	header, _ := json.Marshal(map[string]int{"generation": s.Generation, "screen": s.Index, "count": len(s.Layout), "size": len(data), "encode": int(elapsed.Microseconds())})
	if channel.SendText(string(header)) != nil {
		return false
	}
	for len(data) > 0 {
		n := min(len(data), chunkSize)
		if ctx.Err() != nil || channel.Send(data[:n]) != nil {
			return false
		}
		data = data[n:]
	}
	return true
}

func listen(conn *webrtc.PeerConnection, channel *webrtc.DataChannel, cancel context.CancelCauseFunc) (<-chan struct{}, <-chan command, <-chan struct{}) {
	opened := make(chan struct{})
	stopped := make(chan struct{})
	stop := sync.OnceFunc(func() { close(stopped) })
	incoming := make(chan command, inputBuffer)
	channel.OnOpen(func() { close(opened) })
	conn.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		switch state {
		case webrtc.PeerConnectionStateDisconnected, webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			cancel(io.ErrUnexpectedEOF)
		}
	})
	channel.OnError(func(error) { cancel(io.ErrUnexpectedEOF) })
	channel.OnClose(func() {
		stop()
		cancel(io.ErrUnexpectedEOF)
	})
	channel.OnMessage(func(msg webrtc.DataChannelMessage) {
		var cmd command
		if !msg.IsString || len(msg.Data) > 512 || json.Unmarshal(msg.Data, &cmd) != nil {
			cancel(nil)
			return
		}
		if cmd.Kind == "stop" {
			stop()
			cancel(nil)
			return
		}
		select {
		case incoming <- cmd:
		default:
			cancel(nil)
		}
	})
	return opened, incoming, stopped
}

func report(id string, reply func(string)) func(string, string) {
	return func(kind, value string) {
		raw, _ := json.Marshal(map[string]string{"id": id, "kind": kind, "value": value})
		reply(string(raw))
	}
}
