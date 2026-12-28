//go:build windows && amd64 && cgo

package recovery

import (
	"context"
	"os"
	"sync/atomic"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"golang.org/x/sys/windows"
)

// ServeConsoleLogin は照合済みの端末間接続でログイン前の映像と入力を中継する。
func ServeConsoleLogin(ctx context.Context, link *peer.Link) error {
	defer link.Close()

	session := windows.WTSGetActiveConsoleSessionId()
	if !winconsole.IsLoginSession(session) {
		return os.ErrPermission
	}

	stream, err := openConsoleLogin(ctx, link)
	if err != nil {
		return err
	}

	local, err := winconsole.DialLoginReceiver()
	if err != nil {
		return err
	}

	var sent atomic.Bool
	input := loginInput{link: link, stream: stream, local: local, session: session, shown: sent.Load}
	done := input.receive(ctx)
	defer func() { link.Close(); <-done }()

	err = EncodeConsoleVideo(ctx, LoginVideo{Local: local, Screen: capture.Display{}, Send: func(encoded []byte) error {
		if err := stream.SendLoginFrame(ctx, encoded, time.Second/capture.ConsoleLoginFPS); err != nil {
			return err
		}

		sent.Store(true)

		return nil
	}})

	return notifyConsoleLogin(ctx, loginNotice{stream: stream, session: session, captureErr: err})
}

type loginNotice struct {
	stream     *peer.Stream
	session    uint32
	captureErr error
}

func notifyConsoleLogin(ctx context.Context, notice loginNotice) error {
	stream, session, captureErr := notice.stream, notice.session, notice.captureErr
	if !awaitConsoleLogon(ctx, captureErr, func() (same, unlocked bool) {
		return unlockedPhysicalSession(session)
	}) {
		if err := ctx.Err(); err != nil {
			return err
		}

		return captureErr
	}

	const completionTimeout = 3 * time.Second
	notify, stop := context.WithTimeout(ctx, completionTimeout)
	defer stop()

	same, unlocked := unlockedPhysicalSession(session)
	if !same || !unlocked {
		return os.ErrPermission
	}

	return stream.NotifyConsoleLogin(notify)
}

func unlockedPhysicalSession(session uint32) (same, unlocked bool) {
	if windows.WTSGetActiveConsoleSessionId() != session {
		return false, false
	}

	logon, known := winconsole.CurrentPhysicalLogon()

	return windows.WTSGetActiveConsoleSessionId() == session, known && logon.Session == session
}

func openConsoleLogin(ctx context.Context, link *peer.Link) (*peer.Stream, error) {
	const connectTimeout = 15 * time.Second
	start, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	return link.Open(start, authentication.PhysicalSignIn)
}

type loginInput struct {
	link    *peer.Link
	stream  *peer.Stream
	local   *winconsole.ConsolePipe
	session uint32
	shown   func() bool
}

func (input loginInput) receive(ctx context.Context) <-chan struct{} {
	stream, local, link := input.stream, input.local, input.link
	done := make(chan struct{})
	go func() {
		defer close(done)

		if err := stream.ReceiveLoginInput(ctx, input.apply); err != nil {
			_ = local.Close()
			link.Close()
		}
	}()

	return done
}

func (input loginInput) apply(action signininput.Action) error {
	session, shown, local := input.session, input.shown, input.local
	if !shown() || !winconsole.IsLoginSession(session) {
		return nil
	}

	err := local.SetWriteDeadline(time.Now().Add(time.Second))
	if err == nil {
		err = signininput.Write(local, action)
	}

	if err != nil && !winconsole.IsLoginSession(session) {
		return nil
	}

	return err
}
