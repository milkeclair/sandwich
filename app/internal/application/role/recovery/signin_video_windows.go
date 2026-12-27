//go:build windows && amd64 && cgo

package recovery

import (
	"context"
	"os"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
	"golang.org/x/sys/windows"
)

// ServePhysicalSignIn は照合済みの端末間接続でログイン前の映像と入力を中継する。
func ServePhysicalSignIn(ctx context.Context, link *peer.Link) error {
	defer link.Close()

	session := windows.WTSGetActiveConsoleSessionId()
	if !winconsole.IsPhysicalSignInSession(session) {
		return os.ErrPermission
	}

	start, cancel := context.WithTimeout(ctx, 15*time.Second)
	stream, err := link.Open(start, authentication.PhysicalSignIn)
	cancel()

	if err != nil {
		return err
	}

	local, err := winconsole.DialPhysicalSignInReceiver()
	if err != nil {
		return err
	}

	var sent atomic.Bool
	done := make(chan struct{})
	go func() {
		defer close(done)

		if err := stream.ReceivePhysicalSignInInput(ctx, func(action signininput.Action) error {
			if !sent.Load() || !winconsole.IsPhysicalSignInSession(session) {
				return nil
			}

			err := local.SetWriteDeadline(time.Now().Add(time.Second))
			if err == nil {
				err = signininput.Write(local, action)
			}

			if err != nil && !winconsole.IsPhysicalSignInSession(session) {
				return nil
			}

			return err
		}); err != nil {
			_ = local.Close()
			link.Close()
		}
	}()
	defer func() { link.Close(); <-done }()

	err = EncodePhysicalSignInVideo(ctx, local, capture.Display{}, func(encoded []byte) error {
		if err := stream.SendPhysicalSignInFrame(ctx, encoded, time.Second/capture.PhysicalSignInFPS); err != nil {
			return err
		}

		sent.Store(true)

		return nil
	})
	if ctx.Err() != nil || !winconsole.IsPhysicalConsoleUserSignedIn(session) {
		return err
	}

	notify, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()

	return stream.NotifyPhysicalSignInComplete(notify)
}
