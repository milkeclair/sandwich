//go:build freerdp && cgo

package viewer

import (
	"context"
	"errors"
	"io"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

// Panel は照合した操作側の接続一つと、その操作画面を結び付ける。
type Panel struct {
	id string
	mu sync.Mutex
	panelSession
	panelInput
	panelFrames
}

type panelSession struct {
	cancel context.CancelFunc
	closed bool
	login  *challenge
}

type panelInput struct {
	inputs  chan Command
	signIn  chan signininput.Action
	pending map[int]action
	next    int
}

type panelFrames struct {
	request     chan struct{}
	sent, shown uint64
}

type action struct {
	input.Event
	Generation uint64
	SignIn     *signininput.Action
}

const inputWindow = 32

// NewPanel のidには接続の開始時に発行した操作側のnonceを使う。
func NewPanel(id string) *Panel {
	return &Panel{
		id:     id,
		inputs: make(chan Command, inputWindow), next: 1, pending: make(map[int]action),
		request: make(chan struct{}, 1),
	}
}

// PanelView は復旧画面で必要な表示処理。
type PanelView struct {
	Prompt rdp.Prompt
	Draw   func(Picture)
}

// Run は画面が次の画像を待っている間も入力と切断を処理する。
func (p *Panel) Run(ctx context.Context, link *peer.Link, view PanelView) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	p.mu.Lock()
	if p.closed || p.cancel != nil || len(p.id) != idLength || view.Draw == nil {
		p.mu.Unlock()
		link.Close()

		return rdp.ErrStream
	}

	p.cancel = cancel
	if link.Purpose() == authentication.PhysicalSignIn {
		p.signIn = make(chan signininput.Action, inputWindow)
	}

	controls := p.signIn
	p.mu.Unlock()

	if controls != nil {
		return p.runLogin(ctx, link, loginDisplay{controls: controls, draw: view.Draw})
	}

	return p.runDesktop(ctx, link, view)
}

func (p *Panel) runDesktop(ctx context.Context, link *peer.Link, view PanelView) error {
	desk := NewDesktop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer p.Close()
		p.render(ctx, desk, view.Draw)
	}()
	err := desk.Run(ctx, link, Controls{Prompt: view.Prompt, Commands: p.inputs})
	p.Close()
	<-done

	return err
}

type loginDisplay struct {
	controls <-chan signininput.Action
	draw     func(Picture)
}

func (p *Panel) runLogin(ctx context.Context, link *peer.Link, display loginDisplay) error {
	defer p.Close()
	defer link.Close()

	return registration(link.Recheck).watch(ctx, func(run context.Context) error {
		return readConsoleLogin(run, link, loginControls{next: p.request, commands: display.controls, draw: func(frame []byte) {
			const generation = 1
			p.mu.Lock()

			closed := p.closed
			if !closed {
				p.sent = generation
			}

			p.mu.Unlock()

			if !closed {
				display.draw(Picture{Image: frame, Generation: generation, Codec: "VP9"})
			}
		}})
	})
}

func (p *Panel) render(ctx context.Context, desk *Desktop, draw func(Picture)) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-p.request:
		}

		picture, err := desk.Next(ctx)
		if err != nil {
			return
		}

		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()

			return
		}

		p.sent = picture.Generation
		p.mu.Unlock()
		draw(picture)
	}
}

// Close は画像の待機も終了させる。
func (p *Panel) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stop()
}

func (p *Panel) stop() {
	p.closed = true
	if p.login != nil && p.login.token != "" {
		p.login.token = ""
		close(p.login.ready)
	}

	if p.cancel != nil {
		p.cancel()
	}

	if p.signIn != nil {
		close(p.signIn)

		for range p.signIn {
		}

		p.signIn = nil
	}

	clear(p.pending)
}

// CanResume は認証中の切断と表示済みの画面の通信終了を区別する。
func (p *Panel) CanResume(err error) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.shown != 0 && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, errLoginComplete))
}
