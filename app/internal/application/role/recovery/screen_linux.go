//go:build linux && !android

package recovery

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

// Screen は一つの画面に属する接続の終了を受付に伝える。
type Screen struct {
	Dial    func(context.Context) (net.Conn, error)
	mu      sync.Mutex
	active  net.Conn
	done    chan struct{}
	retired bool
}

func (s *Screen) attach(local net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.retired || s.active != nil {
		return false
	}

	s.active = local
	s.done = make(chan struct{})

	return true
}

func (s *Screen) finish() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active != nil {
		s.active = nil
		close(s.done)
	}
}

// Retire は画面への入出力を先に止める。受付全体を先に止めると、操作側が
// 画面の終了と権限の取り消しを区別できない。
func (s *Screen) Retire() {
	s.mu.Lock()
	s.retired = true
	local, done := s.active, s.done
	s.mu.Unlock()

	if local == nil {
		return
	}

	_ = local.Close()

	select {
	case <-done:
	case <-time.After(drainTimeout):
	}
}

// Serve は画面の接続終了を操作側に通知し終えるまで、その接続を管理する。
func (s *Screen) Serve(ctx context.Context, link *peer.Link) {
	defer s.finish()
	WayVNC(ctx, link, s.connect)
}

func (s *Screen) connect(ctx context.Context) (net.Conn, error) {
	local, err := s.Dial(ctx)
	if err != nil {
		return nil, err
	}

	if !s.attach(local) {
		_ = local.Close()

		return nil, net.ErrClosed
	}

	return local, nil
}
