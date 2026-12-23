//go:build freerdp && cgo

package viewer

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
	"github.com/milkeclair/sandwich/app/internal/transport/vnc"
)

type pausedScreen struct {
	closed chan struct{}
}

func (s pausedScreen) Close() error { close(s.closed); return nil }

func (s pausedScreen) Next() (*vnc.Screen, error) { <-s.closed; return nil, io.EOF }

func (s pausedScreen) Input(uint64, input.Event) error { return io.ErrClosedPipe }

func TestVNCInputFailure(t *testing.T) {
	s := pausedScreen{closed: make(chan struct{})}
	commands := make(chan Command, 1)
	commands <- Command{Generation: 1}

	err := NewDesktop().watchVNC(t.Context(), vncSession{conn: s, display: s}, commands)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestVNCCommandsClosed(t *testing.T) {
	s := pausedScreen{closed: make(chan struct{})}
	commands := make(chan Command)
	close(commands)

	err := NewDesktop().watchVNC(t.Context(), vncSession{conn: s, display: s}, commands)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestVNCDomain(t *testing.T) {
	prompt := vncPrompt(func(context.Context, string) (rdp.Account, error) {
		return rdp.Account{User: "user", Domain: "domain", Password: []byte("fixture")}, nil
	})

	_, _, err := prompt(t.Context(), "display.test")
	if !errors.Is(err, vnc.ErrLogin) {
		t.Fatal(err)
	}
}
