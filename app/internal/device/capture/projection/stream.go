// Package projection はAndroidの共有許可と映像の受け渡しを管理する。
package projection

import (
	"context"
	"image"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

type packet struct {
	data    []byte
	elapsed time.Duration
}

const queueLimit = 8

// Stream は1回の画面共有でのみ有効なVP8の受け渡し先です。
type Stream struct {
	mu        sync.Mutex
	display   capture.Display
	started   bool
	requested bool
	fps       int
	ready     chan struct{}
	done      chan struct{}
	frames    []packet
}

// Prepare はOSの同意後に寸法だけを登録します。
func (s *Stream) Prepare(width, height int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done != nil || width <= 0 || height <= 0 || width > 8192 || height > 8192 {
		return false
	}
	s.fps = 30
	s.display = capture.Display{ID: 1, Bounds: image.Rect(0, 0, width, height)}
	s.ready = make(chan struct{})
	s.done = make(chan struct{})
	return true
}

// Stop は未送信の画像を破棄し、最初の画像を待つ処理を解除します。
func (s *Stream) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done != nil {
		close(s.done)
	}
	s.started = false
	s.requested = false
	s.frames = nil
	s.done = nil
	s.ready = nil
}

// Screens はユーザーが許可した主画面だけを返します。
func (s *Stream) Screens() capture.Layout {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done == nil {
		return nil
	}
	return capture.Layout{s.display}
}

// Started はAndroidが画面取得を開始できるかを返します。
func (s *Stream) Started() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.started
}

// Start は接続相手の検証後に取得を許可し、最初の画像を待ちます。
func (s *Stream) Start(ctx context.Context) bool {
	s.mu.Lock()
	if ctx.Err() != nil || s.done == nil || s.started {
		s.mu.Unlock()
		return false
	}
	s.started = true
	ready, done := s.ready, s.done
	s.mu.Unlock()
	select {
	case <-ctx.Done():
		return false
	case <-done:
		return false
	case <-ready:
		s.mu.Lock()
		defer s.mu.Unlock()
		return ctx.Err() == nil && done == s.done
	}
}

// Publish は送信順に並べられない場合にfalseを返します。
func (s *Stream) Publish(data []byte, elapsed time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.started || len(data) == 0 {
		return false
	}
	// 参照画像を捨てると後続の差分を復号できない。遅延が蓄積したら送信を終了する。
	if len(s.frames) >= queueLimit {
		return false
	}
	if s.ready != nil {
		if data[0]&1 != 0 {
			return false
		}
		close(s.ready)
		s.ready = nil
	}
	s.frames = append(s.frames, packet{data, elapsed})
	return true
}

// Next は未着時に空スライス、共有終了時にnilを返します。
func (s *Stream) Next(d capture.Display) ([]byte, time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.started || s.display != d {
		return nil, 0
	}
	if len(s.frames) == 0 {
		return []byte{}, 0
	}
	next := s.frames[0]
	s.frames[0] = packet{}
	s.frames = s.frames[1:]
	return next.data, next.elapsed
}

// SetRate は共有中の圧縮レートを指定する。
func (s *Stream) SetRate(fps int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started && (fps == 30 || fps == 60) {
		s.fps = fps
	}
}

// Rate はAndroidの映像サービスが使用するフレームレートを返す。
func (s *Stream) Rate() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fps
}

// RequestKeyframe は共有中の更新要求をまとめる。
func (s *Stream) RequestKeyframe() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started {
		s.requested = true
	}
}

// TakeRequest は映像サービスが未処理の要求を一度だけ取得する。
func (s *Stream) TakeRequest() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	requested := s.requested
	s.requested = false
	return requested
}
