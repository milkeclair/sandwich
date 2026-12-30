package viewer

import (
	"context"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"
)

const (
	eventLost = "lost"
	eventEnd  = "end"
)

func (call *stream) answer(ctx context.Context, sdp string) error {
	if err := call.peer.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: sdp}); err != nil {
		return err
	}

	if err := restrictVideo(call.peer, call.av1); err != nil {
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
	call.peer.OnConnectionStateChange(func(phase webrtc.PeerConnectionState) {
		if phase == webrtc.PeerConnectionStateDisconnected || phase == webrtc.PeerConnectionStateFailed {
			call.emit(event{Kind: eventLost})
		}
	})
	call.peer.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		if track.Kind() == webrtc.RTPCodecTypeAudio {
			call.listenAudio(ctx, track)
		} else {
			call.read(ctx, track)
		}
	})
	call.peer.OnDataChannel(func(channel *webrtc.DataChannel) {
		if channel.Label() != "desktop" || !call.channel.CompareAndSwap(nil, channel) {
			call.end()

			return
		}

		channel.OnOpen(func() { call.emit(event{Kind: "open"}) })
		channel.OnClose(func() {
			stop()
			call.emit(event{Kind: eventLost})
		})
		channel.OnMessage(func(msg webrtc.DataChannelMessage) { call.message(msg, stop) })
	})
}

func (call *stream) message(msg webrtc.DataChannelMessage, stop func()) {
	// 最大64画面の隣接情報と計測値が映像ヘッダーに含まれる。
	const maxHeader = 16 * 1024

	if !msg.IsString || len(msg.Data) > maxHeader {
		call.end()

		return
	}

	if string(msg.Data) == `{"stop":true}` {
		stop()
		call.emit(event{Kind: eventEnd, Value: "相手が切断しました。"})

		return
	}

	if string(msg.Data) == `{"lost":true}` {
		call.emit(event{Kind: eventLost})

		return
	}

	call.emit(event{Kind: "header", Value: string(msg.Data)})
}

func (call *stream) send(value string) bool {
	channel := call.channel.Load()

	return channel != nil && len(value) <= 12<<10 && channel.BufferedAmount() < maxMessage && channel.SendText(value) == nil
}
