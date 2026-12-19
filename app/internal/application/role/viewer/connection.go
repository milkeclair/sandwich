package viewer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
	"github.com/pion/webrtc/v4"
)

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
