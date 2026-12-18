// Package viewer はLinux操作側のWebRTC接続を扱います。
package viewer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/pion/webrtc/v4"
)

// Session の操作はアプリのイベント処理で直列化する。
type Session struct{ active *stream }

type stream struct {
	id       string
	peer     *webrtc.PeerConnection
	cancel   context.CancelFunc
	reply    func(string)
	sound    atomic.Bool
	channel  atomic.Pointer[webrtc.DataChannel]
	queued   chan struct{}
	stopping bool
	stopped  chan struct{}
}

type event struct {
	Request uint64 `json:"request,omitempty"`
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Value   string `json:"value"`
	Screen  int    `json:"screen"`
	Codec   string `json:"codec,omitempty"`
}

const (
	idLength    = 36
	maxMessage  = 65536
	maxControl  = 2048
	stopTimeout = 500 * time.Millisecond
)

func (call *stream) emit(e event) {
	e.ID = call.id
	raw, err := json.Marshal(e)
	if err == nil {
		call.reply(string(raw))
	}
}

func (call *stream) end() {
	call.emit(event{Kind: "end", Value: "端末間の通信が途切れました。"})
}

// Close は受信と入力送信をまとめて終了する。
func (v *Session) Close() {
	if call := v.active; call != nil {
		v.active = nil
		call.cancel()
		go func() {
			call.waitStop()
			_ = call.peer.Close()
		}()
	}
}

func (call *stream) waitStop() {
	// 入力の送信直後に閉じるとホストが通信断と判定し、再接続を待ってしまう。
	if !call.stopping {
		return
	}
	select {
	case <-call.stopped:
	case <-time.After(stopTimeout):
	}
}

// Handle は署名の確認が済んだオファーを同梱画面から受け取る。
func (v *Session) Handle(raw string, reply func(string)) {
	var cmd event
	if len(raw) > maxMessage || json.Unmarshal([]byte(raw), &cmd) != nil || len(cmd.ID) != idLength {
		return
	}
	if cmd.Kind == "offer" && v.active == nil {
		v.start(cmd, reply)
		return
	}
	call := v.active
	if call == nil || call.id != cmd.ID {
		return
	}
	switch cmd.Kind {
	case "stop":
		v.Close()
	case "input":
		if !call.send(cmd.Value) {
			call.end()
		} else if cmd.Value == `{"kind":"stop"}` {
			call.stopping = true
		}
	case "painted":
		select {
		case <-call.queued:
		default:
		}
	case "stats":
		go call.stats(cmd.Request)
	}
}

func (v *Session) start(cmd event, reply func(string)) {
	conn, err := peer.New()
	call := &stream{peer: conn, id: cmd.ID, reply: reply}
	if err != nil {
		call.end()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	call.cancel = cancel
	v.active = call
	call.listen(ctx)
	go func() {
		if call.answer(ctx, cmd.Value) != nil && ctx.Err() == nil {
			call.end()
		}
	}()
}

func (call *stream) answer(ctx context.Context, sdp string) error {
	if err := call.peer.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: sdp}); err != nil {
		return err
	}
	answer, err := call.peer.CreateAnswer(nil)
	if err != nil {
		return err
	}
	ready := webrtc.GatheringCompletePromise(call.peer)
	if err = call.peer.SetLocalDescription(answer); err != nil {
		return err
	}
	const timeout = 5 * time.Second
	wait, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case <-ready:
	case <-wait.Done():
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	call.emit(event{Kind: "answer", Value: call.peer.LocalDescription().SDP})
	return nil
}

func (call *stream) listen(ctx context.Context) {
	call.queued = make(chan struct{}, maxPending)
	call.stopped = make(chan struct{})
	stop := sync.OnceFunc(func() { close(call.stopped) })
	call.peer.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		switch state {
		case webrtc.PeerConnectionStateDisconnected, webrtc.PeerConnectionStateFailed:
			call.emit(event{Kind: "lost"})
		}
	})
	call.peer.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) { call.read(ctx, track) })
	call.peer.OnDataChannel(func(channel *webrtc.DataChannel) {
		if channel.Label() == "audio" && call.sound.CompareAndSwap(false, true) {
			channel.OnMessage(func(msg webrtc.DataChannelMessage) {
				if ctx.Err() == nil && !msg.IsString && len(msg.Data) == audio.Size {
					call.emit(event{Kind: "audio", Value: base64.StdEncoding.EncodeToString(msg.Data)})
				}
			})
			return
		}
		if channel.Label() != "desktop" || !call.channel.CompareAndSwap(nil, channel) {
			call.end()
			return
		}
		channel.OnOpen(func() { call.emit(event{Kind: "open"}) })
		channel.OnClose(func() {
			stop()
			call.emit(event{Kind: "lost"})
		})
		channel.OnMessage(func(msg webrtc.DataChannelMessage) {
			if !msg.IsString || len(msg.Data) > maxControl {
				call.end()
				return
			}
			if string(msg.Data) == `{"stop":true}` {
				stop()
				call.emit(event{Kind: "end", Value: "相手が切断しました。"})
				return
			}
			if string(msg.Data) == `{"lost":true}` {
				call.emit(event{Kind: "lost"})
				return
			}
			call.emit(event{Kind: "header", Value: string(msg.Data)})
		})
	})
}

func (call *stream) send(value string) bool {
	channel := call.channel.Load()
	return channel != nil && len(value) <= maxControl && channel.BufferedAmount() < maxMessage && channel.SendText(value) == nil
}

func (call *stream) stats(request uint64) {
	for _, entry := range call.peer.GetStats() {
		pair, ok := entry.(webrtc.ICECandidatePairStats)
		if ok && pair.Nominated && pair.State == webrtc.StatsICECandidatePairStateSucceeded {
			raw, err := json.Marshal(pair)
			if err == nil {
				call.emit(event{Kind: "stats", Request: request, Value: string(raw)})
			}
			return
		}
	}
	call.emit(event{Kind: "stats", Request: request, Value: "{}"})
}
