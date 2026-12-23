//go:build freerdp && cgo

package viewer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/device/input"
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
}

const inputWindow = 32

// NewPanel のidには接続の開始時に発行した操作側のnonceを使う。
func NewPanel(id string) *Panel {
	return &Panel{
		id:          id,
		panelInput:  panelInput{inputs: make(chan Command, inputWindow), next: 1, pending: make(map[int]action)},
		panelFrames: panelFrames{request: make(chan struct{}, 1)},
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
	p.mu.Unlock()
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
}

// Handle はWailsから別々のgoroutineで届く操作を送信順に戻す。
func (p *Panel) Handle(raw string) {
	var msg action
	if len(raw) > maxControl || json.Unmarshal([]byte(raw), &msg) != nil || msg.ID != p.id {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	if msg.Kind == "stop" {
		p.shown = 0
		p.stop()
		return
	}
	if msg.Seq < p.next {
		return
	}
	if msg.Seq-p.next >= inputWindow {
		p.stop()
		return
	}
	if _, exists := p.pending[msg.Seq]; exists {
		return
	}
	p.pending[msg.Seq] = msg
	for {
		item, ok := p.pending[p.next]
		if !ok {
			return
		}
		delete(p.pending, p.next)
		p.next++
		p.apply(item)
		if p.closed {
			return
		}
	}
}

func (p *Panel) apply(msg action) {
	switch msg.Kind {
	case "next":
		select {
		case p.request <- struct{}{}:
		default:
		}
	case "shown":
		if msg.Generation == p.sent {
			p.shown = p.sent
		}
	case "move", "button", "key", "wheel", "reset":
		if p.shown == 0 || msg.Generation != p.shown || p.shown != p.sent {
			return
		}
		select {
		case p.inputs <- Command{Generation: msg.Generation, Event: msg.Event}:
		default:
			// 解放だけを落とすとキーが押されたままになる。
			p.stop()
		}
	}
}

// CanResume は認証中の切断と表示済みの画面の通信終了を区別する。
func (p *Panel) CanResume(err error) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.shown != 0 && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF))
}
