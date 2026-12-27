package peer

import (
	"context"
	"io"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

const signInDone = 1
const signInAcknowledged = 2

// NotifyPhysicalSignInComplete は同じ端末の物理サインインを確認した受信側が送る。
func (s *Stream) NotifyPhysicalSignInComplete(ctx context.Context) error {
	link := s.link
	if link.Purpose() != authentication.PhysicalSignIn || link.signIn.sender == nil {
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
	if err := s.readSignInNotice(signInAcknowledged); err != nil {
		return err
	}
	return link.Recheck(ctx)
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
	if _, err := s.Write([]byte{signInAcknowledged}); err != nil {
		return err
	}
	link.signIn.completed.Store(true)
	return nil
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
