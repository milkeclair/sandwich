package peer

import (
	"context"
	"crypto/ed25519"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/pion/webrtc/v4"
)

type participants struct {
	Self, Target  pairing.Device
	Local, Remote string
}

// Recovery は照合を終えた両端の情報。許可の取り消しは接続開始直前にも確認する。
type Recovery struct {
	participants
	Purpose authentication.Purpose
	Origin  string
	Allowed func(context.Context, pairing.Device) (bool, error)
}

type lifecycle struct {
	done     chan struct{}
	close    sync.Once
	accepted bool
	taken    bool
}

// Link は復旧用の接続を一度だけ開く。接続情報の交換は同じgoroutineで行う。
type Link struct {
	lifecycle
	recovery Recovery
	conn     *webrtc.PeerConnection
	ready    chan *Stream
	signIn   signInVideo
}

// NewLink は通常共有とは独立したバイナリ通信用の接続を用意する。
func NewLink(ctx context.Context, recovery Recovery) (*Link, error) {
	return NewRoutedLink(ctx, LinkRoute{Recovery: recovery, Config: config()})
}

// LinkRoute は復旧通信に使う WebRTC の接続設定を指定する。
type LinkRoute struct {
	Recovery Recovery
	Config   webrtc.Configuration
	Settings webrtc.SettingEngine
}

// NewRoutedLink は指定された経路の設定で、認証済みの復旧接続を開く。
func NewRoutedLink(ctx context.Context, route LinkRoute) (*Link, error) {
	return newLink(ctx, route.Recovery, network{config: route.Config, settings: route.Settings})
}

func newLink(ctx context.Context, recovery Recovery, route network) (*Link, error) {
	if err := recovery.check(ctx); err != nil {
		return nil, err
	}

	route.settings.DetachDataChannels()
	route.settings.EnableDataChannelBlockWrite(true)

	conn, err := connect(nil, route)
	if err != nil {
		return nil, err
	}

	link := &Link{recovery: recovery, conn: conn, ready: make(chan *Stream, 1), done: make(chan struct{})}
	// 両端が同じ番号を予約する。相手側からの追加チャネルを操作経路にしない。
	agreed, id := true, uint16(0)

	channel, err := conn.CreateDataChannel(string(recovery.Purpose), &webrtc.DataChannelInit{Negotiated: &agreed, ID: &id})
	if err != nil {
		link.Close()

		return nil, err
	}

	conn.OnDataChannel(func(*webrtc.DataChannel) { go link.Close() })
	conn.OnConnectionStateChange(func(phase webrtc.PeerConnectionState) {
		if phase == webrtc.PeerConnectionStateDisconnected || phase == webrtc.PeerConnectionStateFailed || phase == webrtc.PeerConnectionStateClosed {
			go link.Close()
		}
	})
	channel.OnOpen(func() {
		raw, err := channel.DetachWithDeadline()
		if err != nil {
			go link.Close()

			return
		}

		select {
		case link.ready <- &Stream{channel: raw, link: link}:
		case <-link.done:
			_ = raw.Close()
		}
	})

	return link, nil
}

func (r Recovery) check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !r.Purpose.IsRecovery() {
		return pairing.ErrKey
	}

	if r.Origin == "" || len(r.Local) != 36 || len(r.Remote) != 36 || r.Local == r.Remote || r.Allowed == nil || !r.Target.Bound() {
		return pairing.ErrKey
	}

	if _, err := r.Self.PublicKey(); err != nil {
		return err
	}

	if _, err := r.Target.PublicKey(); err != nil {
		return err
	}

	ok, err := r.Allowed(ctx, r.Target)
	if err != nil {
		return err
	}

	if !ok || r.Self.Key == r.Target.Key {
		return pairing.ErrKey
	}

	return ctx.Err()
}

// Open は相手の署名と現在の許可を確認した後だけデータを渡す。
func (link *Link) Open(ctx context.Context, purpose authentication.Purpose) (*Stream, error) {
	if purpose != link.recovery.Purpose || !link.accepted || link.taken {
		return nil, pairing.ErrKey
	}

	link.taken = true
	select {
	case <-ctx.Done():
		link.Close()

		return nil, ctx.Err()
	case <-link.done:
		return nil, ErrClosed
	case stream := <-link.ready:
		if err := link.recovery.check(ctx); err != nil {
			link.Close()

			return nil, err
		}

		select {
		case <-link.done:
			return nil, ErrClosed
		default:
			return stream, nil
		}
	}
}

// Close は接続の中止時にも受信待ちを解除する。
func (link *Link) Close() {
	link.close.Do(func() { close(link.done); _ = link.conn.Close() })
}

// Done は WebRTC 接続を閉じたときに通知する。
func (link *Link) Done() <-chan struct{} { return link.done }

func (r Recovery) sign(key ed25519.PrivateKey, desc *webrtc.SessionDescription) (authentication.Description, error) {
	if len(key) != ed25519.PrivateKeySize || authentication.Identity(key).Key != r.Self.Key {
		return authentication.Description{}, pairing.ErrKey
	}

	msg := authentication.Description{Type: desc.Type.String(), Local: r.Local, Remote: r.Remote, SDP: desc.SDP}
	sig, err := msg.Seal(authentication.Sender{Purpose: r.Purpose, Origin: r.Origin, Key: key, Peer: r.Target})
	msg.Signature = sig

	return msg, err
}

// Recheck は通信開始後も接続時と同じ相手に許可があるか確認する。
func (link *Link) Recheck(ctx context.Context) error {
	return link.recovery.check(ctx)
}
