// Package viewer はLinux操作側のWebRTC接続を扱います。
package viewer

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/pion/webrtc/v4"
)

// Session の操作はアプリのイベント処理で直列化する。
type Session struct{ active *stream }

type shutdown struct {
	cancel   context.CancelFunc
	stopped  chan struct{}
	stopping bool
}

type playback struct {
	frames  [maxScreens]atomic.Pointer[videoTrack]
	av1     bool
	sound   atomic.Bool
	channel atomic.Pointer[webrtc.DataChannel]
	queued  chan struct{}
}

type stream struct {
	shutdown
	playback
	id    string
	peer  *webrtc.PeerConnection
	reply func(string)
}

type videoInfo struct {
	Screen int    `json:"screen"`
	Codec  string `json:"codec,omitempty"`
}

type event struct {
	videoInfo
	Request uint64 `json:"request,omitempty"`
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Value   string `json:"value"`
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
	call.emit(event{Kind: eventEnd, Value: "端末間の通信が途切れました。"})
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
		v.start(incomingOffer{id: cmd.ID, sdp: cmd.Value, av1: cmd.Codec == webrtc.MimeTypeAV1}, reply)

		return
	}

	call := v.active
	if call == nil || call.id != cmd.ID {
		return
	}

	v.dispatch(cmd)
}

func (v *Session) dispatch(cmd event) {
	call := v.active

	switch cmd.Kind {
	case "stop":
		v.Close()
	case "input":
		if !call.send(cmd.Value) {
			call.end()
		} else if cmd.Value == `{"kind":"stop"}` || cmd.Value == `{"kind":"stop","expired":true}` {
			call.stopping = true
		}
	case "refresh":
		if !call.refresh(cmd.Screen) {
			call.end()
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

type incomingOffer struct {
	id, sdp string
	av1     bool
}

func (v *Session) start(offer incomingOffer, reply func(string)) {
	conn, err := peer.New()

	call := &stream{peer: conn, av1: offer.av1, id: offer.id, reply: reply}
	if err != nil {
		call.end()

		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	call.cancel = cancel
	v.active = call
	call.listen(ctx)
	go func() {
		if call.answer(ctx, offer.sdp) != nil && ctx.Err() == nil {
			call.end()
		}
	}()
}
