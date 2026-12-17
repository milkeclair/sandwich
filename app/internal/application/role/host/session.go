package host

import (
	"bytes"
	"context"
	"encoding/json"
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

type Session struct {
	mu       sync.Mutex
	id       string
	cancel   context.CancelFunc
	messages chan message
	stopped  bool
}
type message struct{ Kind, ID, SDP string }

func (s *Session) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cancel != nil
}

func (s *Session) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *Session) Receive(raw string, reply func(string)) {
	var m message
	if len(raw) > 55000 || json.Unmarshal([]byte(raw), &m) != nil || len(m.ID) != 36 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return
	}
	if m.Kind == "allow" && s.cancel == nil {
		ctx, cancel := context.WithCancel(context.Background())
		s.id, s.cancel, s.messages = m.ID, cancel, make(chan message, 8)
		go s.run(ctx, cancel, m.ID, s.messages, reply)
		return
	}
	if s.cancel == nil || s.id != m.ID {
		return
	}
	if m.Kind == "stop" {
		s.cancel()
		return
	}
	if m.Kind != "answer" {
		return
	}
	select {
	case s.messages <- m:
	default:
		s.cancel()
	}
}

func (s *Session) run(ctx context.Context, cancel context.CancelFunc, id string, messages <-chan message, reply func(string)) {
	notify := func(kind, value string) {
		raw, _ := json.Marshal(map[string]string{"id": id, "kind": kind, "value": value})
		reply(string(raw))
	}
	reason := "接続を終了しました。"
	defer func() {
		cancel()
		s.mu.Lock()
		s.cancel = nil
		s.mu.Unlock()
		notify("end", reason)
	}()
	d := desktop{screens: platform.Screens, gate: input.New(), close: func() {}}
	if !d.open(ctx) {
		reason = "Waylandの画面共有と遠隔入力を許可できません。RemoteDesktopとScreenCastの対応を確認してください。"
		return
	}
	defer d.close()
	screens := d.screens()
	if len(screens) == 0 {
		reason = "モニターを取得できません。"
		return
	}
	pc, err := peer.New()
	if err != nil {
		return
	}
	defer pc.Close()
	video, err := attach(pc, len(screens))
	if err != nil {
		return
	}
	if d.video != nil {
		video.source = d.video
	}
	defer video.reset()
	ch, err := pc.CreateDataChannel("desktop", nil)
	if err != nil {
		return
	}
	opened := make(chan struct{})
	incoming := make(chan command, 128)
	ch.OnOpen(func() { close(opened) })
	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		switch state {
		case webrtc.PeerConnectionStateDisconnected, webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			cancel()
		}
	})
	ch.OnError(func(error) { cancel() })
	ch.OnClose(cancel)
	ch.OnMessage(func(msg webrtc.DataChannelMessage) {
		var c command
		if !msg.IsString || len(msg.Data) > 512 || json.Unmarshal(msg.Data, &c) != nil {
			cancel()
			return
		}
		if c.Kind == "stop" {
			cancel()
			return
		}
		select {
		case incoming <- c:
		default:
			cancel()
		}
	})
	offer, err := peer.Offer(ctx, pc)
	if err != nil || offer == nil {
		return
	}
	notify("offer", offer.SDP)
	timeout := time.NewTimer(30 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timeout.C:
			reason = "直接接続できません。"
			return
		case m := <-messages:
			if m.Kind == "answer" {
				if pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: m.SDP}) != nil {
					return
				}
			}
		case <-opened:
			reason = serve(ctx, cancel, id, ch, incoming, screens, notify, video, d)
			return
		}
	}
}

func serve(ctx context.Context, cancel context.CancelFunc, id string, ch *webrtc.DataChannel, incoming <-chan command, screens capture.Layout, notify func(string, string), video *video, d desktop) string {
	gate := d.gate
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
	const end = "操作を終了しました。"
	if ctx.Err() != nil {
		return "画面収録・操作権限と画面ロックを確認してください。"
	}
	view := selection{Layout: screens, Generation: 1}
	notify("active", "")
	ticker := time.NewTicker(video.interval)
	defer ticker.Stop()
	var last []byte
	var sent time.Time
	for {
		select {
		case <-ctx.Done():
			return end

		case c := <-incoming:
			if ctx.Err() != nil {
				return end
			}
			if c.Kind == "alive" {
				apply(input.Event{Kind: "alive"})
				continue
			}
			if c.Kind == "select" {
				apply(input.Event{Kind: "reset"})
				if !view.change(c) {
					return end
				}
				last = nil
				video.reset()
				continue
			}
			e, ok := view.event(c)
			if !ok {
				continue
			}
			if e.Kind == "move" || e.Kind == "button" {
				if !slices.Equal(screens, d.screens()) {
					return "画面構成が変わりました。再接続してください。"
				}
			}
			if e.Kind == "button" && e.Down {
				apply(input.Event{Kind: "move", X: e.X, Y: e.Y})
			}
			apply(e)
		case <-ticker.C:
			if !slices.Equal(screens, d.screens()) {
				return "画面構成が変わりました。再接続してください。"
			}
			if ch.BufferedAmount() > 65536 {
				continue
			}
			data, elapsed := video.snapshot(screens[view.Index])
			if ctx.Err() != nil {
				return end
			}
			if data == nil {
				return "画面取得または映像の圧縮に失敗しました。"
			}
			if len(data) == 0 {
				continue
			}
			if len(video.tracks) > 0 {
				if last == nil || time.Since(sent) >= time.Second {
					meta, _ := json.Marshal(map[string]int{"generation": view.Generation, "screen": view.Index, "count": len(screens), "encode": int(elapsed.Microseconds()), "video": 1})
					if ch.SendText(string(meta)) != nil {
						return end
					}
					last, sent = data, time.Now()
				}
				if video.write(view.Index, data) != nil {
					return end
				}
				continue
			}
			if bytes.Equal(data, last) && time.Since(sent) < time.Second {
				continue
			}
			if !sendFrame(ctx, ch, view, data, elapsed) {
				return end
			}
			last, sent = data, time.Now()
		}
	}
}

func sendFrame(ctx context.Context, ch *webrtc.DataChannel, s selection, data []byte, elapsed time.Duration) bool {
	header, _ := json.Marshal(map[string]int{"generation": s.Generation, "screen": s.Index, "count": len(s.Layout), "size": len(data), "encode": int(elapsed.Microseconds())})
	if ch.SendText(string(header)) != nil {
		return false
	}
	for len(data) > 0 {
		n := min(len(data), 16384)
		if ctx.Err() != nil || ch.Send(data[:n]) != nil {
			return false
		}
		data = data[n:]
	}
	return true
}
