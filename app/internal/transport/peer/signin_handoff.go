package peer

import (
	"bytes"
	"context"
	"io"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

const (
	signInDone         = 1
	signInAcknowledged = 2
	signInAction       = 3
)

// NotifyPhysicalSignInComplete は同じ端末の物理サインインを確認した受信側が送る。
func (s *Stream) NotifyPhysicalSignInComplete(ctx context.Context) error {
	link := s.link
	if link.Purpose() != authentication.PhysicalSignIn || link.signIn.sender == nil || !link.signIn.notifying.CompareAndSwap(false, true) {
		return pairing.ErrKey
	}

	if err := link.Recheck(ctx); err != nil {
		return err
	}

	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()

	if _, err := s.Write([]byte{signInDone}); err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-link.done:
		return ErrClosed
	case <-link.signIn.ack:
		return link.Recheck(ctx)
	}
}

// WaitPhysicalSignInComplete は署名で照合した相手からの終了通知だけを受け入れる。
func (s *Stream) WaitPhysicalSignInComplete(ctx context.Context) error {
	link := s.link
	if link.Purpose() != authentication.PhysicalSignIn || link.signIn.receiver == nil {
		return pairing.ErrKey
	}

	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()

	if err := s.readSignInNotice(signInDone); err != nil {
		return err
	}

	if err := link.Recheck(ctx); err != nil {
		return err
	}

	link.signIn.control.Lock()

	_, err := s.Write([]byte{signInAcknowledged})
	if err == nil {
		link.signIn.completed.Store(true)
	}

	link.signIn.control.Unlock()

	if err != nil {
		return err
	}

	return nil
}

// SendPhysicalSignInAction は照合済みの操作側から、物理サインイン画面の操作を1件送る。
func (s *Stream) SendPhysicalSignInAction(ctx context.Context, action signininput.Action) error {
	link := s.link
	if link.Purpose() != authentication.PhysicalSignIn || link.signIn.receiver == nil {
		return pairing.ErrKey
	}

	var message bytes.Buffer
	_ = message.WriteByte(signInAction)
	defer func() { clear(message.Bytes()) }()

	if err := signininput.Write(&message, action); err != nil {
		return err
	}

	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()
	link.signIn.control.Lock()
	defer link.signIn.control.Unlock()

	if link.signIn.completed.Load() {
		return ErrClosed
	}

	if err := link.Recheck(ctx); err != nil {
		return err
	}

	_, err := s.Write(message.Bytes())

	return err
}

// ReceivePhysicalSignInInput は受信側で操作と完了応答を同じ順序付き通信から読む。
func (s *Stream) ReceivePhysicalSignInInput(ctx context.Context, apply func(signininput.Action) error) error {
	link := s.link
	if apply == nil || link.Purpose() != authentication.PhysicalSignIn || link.signIn.sender == nil {
		return pairing.ErrKey
	}

	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()

	for {
		var kind [1]byte
		if _, err := io.ReadFull(s, kind[:]); err != nil {
			return err
		}

		switch kind[0] {
		case signInAction:
			if err := s.applySignInInput(ctx, apply); err != nil {
				return err
			}
		case signInAcknowledged:
			if !link.signIn.notifying.Load() {
				return pairing.ErrKey
			}

			close(link.signIn.ack)

			return nil
		default:
			return pairing.ErrKey
		}
	}
}

func (s *Stream) applySignInInput(ctx context.Context, apply func(signininput.Action) error) error {
	action, err := signininput.Read(s)
	if err != nil {
		return err
	}

	if s.link.signIn.notifying.Load() {
		return nil
	}

	if err := s.link.Recheck(ctx); err != nil {
		return err
	}

	return apply(action)
}

func (s *Stream) readSignInNotice(want byte) error {
	var notice [1]byte
	if _, err := io.ReadFull(s, notice[:]); err != nil {
		return err
	}

	if notice[0] != want {
		return pairing.ErrKey
	}

	return nil
}

// PhysicalSignInTarget は照合済みの操作側に引き継ぎ先とサインイン完了通知の有無を返す。
func (link *Link) PhysicalSignInTarget(local string) (target pairing.Device, confirmed, ok bool) {
	if !link.accepted || !link.taken || link.Purpose() != authentication.PhysicalSignIn ||
		link.signIn.receiver == nil || local != link.recovery.Local {
		return pairing.Device{}, false, false
	}

	return link.recovery.Target, link.signIn.completed.Load(), true
}
