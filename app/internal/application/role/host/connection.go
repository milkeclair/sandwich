package host

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"sync/atomic"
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

type stopNotice struct {
	send    func(string) error
	result  string
	stopped <-chan struct{}
}

func notifyViewer(n stopNotice) {
	send, result, stopped := n.send, n.result, n.stopped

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

type disconnect struct {
	cause   error
	expired bool
}

func outcome(loss disconnect) string {
	cause, expired := loss.cause, loss.expired

	if errors.Is(cause, errLease) {
		return eventExpired
	}

	if expired || errors.Is(cause, io.ErrUnexpectedEOF) {
		return "lost"
	}

	return eventEnd
}

type handshake struct {
	conn   *webrtc.PeerConnection
	opened <-chan struct{}
	answer <-chan string
}

func (s *Session) negotiate(ctx context.Context, sessionID string, attempt handshake) string {
	offer, err := peer.Offer(ctx, attempt.conn)
	if err != nil || offer == nil {
		return end
	}

	if ctx.Err() != nil || s.Offer == nil || !s.Offer(sessionID, offer.SDP) {
		return "接続情報を送信できません。"
	}

	return attempt.await(ctx)
}

func (attempt handshake) await(ctx context.Context) string {
	timeout := time.NewTimer(connectTimeout)
	defer timeout.Stop()

	for {
		select {
		case <-ctx.Done():
			return end
		case <-timeout.C:
			return "直接接続できません。"
		case sdp := <-attempt.answer:
			if attempt.conn.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: sdp}) != nil {
				return end
			}
		case <-attempt.opened:
			return ""
		}
	}
}

type channelsIn struct {
	opened, stopped <-chan struct{}
	incoming        <-chan command
	enable          func()
}
type controlPath struct {
	conn    *webrtc.PeerConnection
	channel *webrtc.DataChannel
	waiting bool
}

func listen(path controlPath, cancel context.CancelCauseFunc) channelsIn {
	conn, channel := path.conn, path.channel
	opened := make(chan struct{})
	stopped := make(chan struct{})
	stop := sync.OnceFunc(func() { close(stopped) })
	commands := &incomingControl{queue: make(chan command, inputBuffer), stop: stop, cancel: cancel}
	commands.enabled.Store(!path.waiting)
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
	channel.OnMessage(commands.receive)

	return channelsIn{
		opened: opened, incoming: commands.queue, stopped: stopped,
		enable: func() { commands.enabled.Store(true) },
	}
}

type incomingControl struct {
	queue   chan command
	stop    func()
	cancel  context.CancelCauseFunc
	enabled atomic.Bool
}

func (commands *incomingControl) receive(msg webrtc.DataChannelMessage) {
	var cmd command
	if !msg.IsString || len(msg.Data) > 512 || json.Unmarshal(msg.Data, &cmd) != nil {
		commands.cancel(nil)

		return
	}

	if cmd.Kind == "stop" {
		commands.stop()

		if cmd.Expired {
			commands.cancel(errLease)
		} else {
			commands.cancel(nil)
		}

		return
	}

	if !commands.enabled.Load() {
		return
	}

	select {
	case commands.queue <- cmd:
	default:
		commands.cancel(nil)
	}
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
