//go:build windows && amd64 && cgo

package recovery

import (
	"context"
	"errors"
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

	stream, err := openPhysicalSignIn(ctx, link)
	if err != nil {
		return err
	}

	local, err := winconsole.DialPhysicalSignInReceiver()
	if err != nil {
		return err
	}

	var sent atomic.Bool
	done := receiveSignInInput(ctx, link, stream, local, signInInput(session, sent.Load, local))
	defer func() { link.Close(); <-done }()

	err = EncodePhysicalSignInVideo(ctx, local, capture.Display{}, func(encoded []byte) error {
		if err := stream.SendPhysicalSignInFrame(ctx, encoded, time.Second/capture.PhysicalSignInFPS); err != nil {
			return err
		}

		sent.Store(true)

		return nil
	})
	if ctx.Err() != nil || errors.Is(err, capture.ErrLocalStop) || !winconsole.IsPhysicalConsoleUserSignedIn(session) {
		return err
	}

	const completionTimeout = 3 * time.Second
	notify, stop := context.WithTimeout(ctx, completionTimeout)
	defer stop()

	return stream.NotifyPhysicalSignInComplete(notify)
}

func openPhysicalSignIn(ctx context.Context, link *peer.Link) (*peer.Stream, error) {
	const connectTimeout = 15 * time.Second
	start, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	return link.Open(start, authentication.PhysicalSignIn)
}

func receiveSignInInput(ctx context.Context, link *peer.Link, stream *peer.Stream, local *winconsole.ConsolePipe, apply func(signininput.Action) error) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)

		if err := stream.ReceivePhysicalSignInInput(ctx, apply); err != nil {
			_ = local.Close()
			link.Close()
		}
	}()

	return done
}

func signInInput(session uint32, shown func() bool, local *winconsole.ConsolePipe) func(signininput.Action) error {
	return func(action signininput.Action) error {
		if !shown() || !winconsole.IsPhysicalSignInSession(session) {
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
	}
}
