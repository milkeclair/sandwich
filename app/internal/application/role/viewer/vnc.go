//go:build freerdp && cgo

package viewer

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
	"github.com/milkeclair/sandwich/app/internal/transport/vnc"
)

func (desk *Desktop) runVNC(ctx context.Context, link *peer.Link, controls Controls) error {
	conn, name, err := openVNC(ctx, link)
	if err != nil {
		return err
	}

	display, err := vnc.Connect(ctx, vnc.Connection{Conn: conn, Host: name, Prompt: vncPrompt(controls.Prompt)})
	if err != nil {
		return err
	}

	return desk.watchVNC(ctx, vncSession{conn: conn, display: display}, controls.Commands)
}

func openVNC(ctx context.Context, link *peer.Link) (peer.VNCConn, string, error) {
	const timeout = 15 * time.Second
	start, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, err := link.OpenVNC(start)
	if err != nil {
		return nil, "", err
	}

	name, err := conn.ReadName(start)
	if err != nil {
		_ = conn.Close()

		return nil, "", err
	}

	return conn, name, nil
}

func vncPrompt(prompt rdp.Prompt) vnc.Prompt {
	if prompt == nil {
		return nil
	}

	return func(ctx context.Context, name string) (string, []byte, error) {
		account, err := prompt(ctx, name)
		if err != nil {
			clear(account.Password)

			return "", nil, err
		}

		if account.Domain != "" {
			clear(account.Password)

			return "", nil, vnc.ErrLogin
		}

		return account.User, account.Password, nil
	}
}

type vncDisplay interface {
	Next() (*vnc.Screen, error)
	Input(uint64, input.Event) error
}

type vncSession struct {
	conn    io.Closer
	display vncDisplay
}

func (desk *Desktop) watchVNC(ctx context.Context, session vncSession, commands <-chan Command) error {
	conn, display := session.conn, session.display

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var workers sync.WaitGroup
	// 画面に変化がない間はNextが戻らないため、入力を別に受け取る。
	workers.Go(func() {
		for ctx.Err() == nil {
			frame, err := display.Next()
			if err != nil {
				cancel(err)

				return
			}

			desk.discard()
			desk.frames <- (*rdp.Screen)(frame)
		}
	})
	workers.Go(func() {
		cancel(session.input(ctx, commands))
	})
	<-ctx.Done()
	_ = conn.Close()
	workers.Wait()

	return context.Cause(ctx)
}

func (session vncSession) input(ctx context.Context, commands <-chan Command) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case cmd, ok := <-commands:
			if !ok || ctx.Err() != nil {
				return context.Canceled
			}

			if err := session.display.Input(cmd.Generation, cmd.Event); err != nil {
				return err
			}
		}
	}
}
