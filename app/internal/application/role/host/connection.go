package host

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/pion/webrtc/v4"
)

const (
	eventExpired = "expired"
	eventEnd     = "end"
	resetInput   = "reset"
)

func (s *Session) termination(result string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.halt != "" {
		return s.halt
	}

	return result
}

func notifyViewer(send func(string) error, result string, stopped <-chan struct{}) {
	if result == "lost" {
		_ = send(`{"lost":true}`)

		return
	}

	message := `{"stop":true}`
	// 相手は失効の判定を仲介先に任せ、直接通知だけなら登録の確認切れとして止める。
	if result == "revoked" || result == "viewer_revoked" || result == eventExpired {
		message = `{"stop":true,"expired":true}`
	}

	if send(message) != nil {
		return
	}

	// 送信直後に接続を閉じると、相手が手動切断を通信断と判定して再接続する。
	select {
	case <-stopped:
	case <-time.After(stopTimeout):
	}
}

func outcome(cause error, expired bool) string {
	if errors.Is(cause, errLease) {
		return eventExpired
	}

	if expired || errors.Is(cause, io.ErrUnexpectedEOF) {
		return "lost"
	}

	return eventEnd
}

func (s *Session) negotiate(ctx context.Context, sessionID string, conn *webrtc.PeerConnection, opened <-chan struct{}, answer <-chan string) string {
	offer, err := peer.Offer(ctx, conn)
	if err != nil || offer == nil {
		return end
	}

	if ctx.Err() != nil || s.Offer == nil || !s.Offer(sessionID, offer.SDP) {
		return "接続情報を送信できません。"
	}

	return await(ctx, conn, opened, answer)
}

func await(ctx context.Context, conn *webrtc.PeerConnection, opened <-chan struct{}, answer <-chan string) string {
	timeout := time.NewTimer(connectTimeout)
	defer timeout.Stop()

	for {
		select {
		case <-ctx.Done():
			return end
		case <-timeout.C:
			return "直接接続できません。"
		case sdp := <-answer:
			if conn.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: sdp}) != nil {
				return end
			}
		case <-opened:
			return ""
		}
	}
}

func listen(conn *webrtc.PeerConnection, channel *webrtc.DataChannel, cancel context.CancelCauseFunc) (<-chan struct{}, <-chan command, <-chan struct{}) {
	opened := make(chan struct{})
	stopped := make(chan struct{})
	stop := sync.OnceFunc(func() { close(stopped) })
	incoming := make(chan command, inputBuffer)
	channel.OnOpen(func() { close(opened) })
	conn.OnConnectionStateChange(func(phase webrtc.PeerConnectionState) {
		if phase == webrtc.PeerConnectionStateDisconnected || phase == webrtc.PeerConnectionStateFailed || phase == webrtc.PeerConnectionStateClosed {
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

			if cmd.Expired {
				cancel(errLease)
			} else {
				cancel(nil)
			}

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

// ViewerRevoked は画面側の通知を待たずに共有を止め、受信端末自身の失効と区別する。
func (s *Session) ViewerRevoked() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cancel != nil && s.halt == "" {
		s.halt = "viewer_revoked"
		s.cancel()
	}
}
