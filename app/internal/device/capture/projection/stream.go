// Package projection はAndroidの共有許可と映像の受け渡しを管理する。
package projection

import (
	"context"
	"image"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

type buffers struct {
	latest, reading *image.RGBA
}

type lifecycle struct {
	compression      *compressed
	started, updated bool
	ready, done      chan struct{}
}

// Stream は現在の共有セッションに限り最新の画像を保持する。
type Stream struct {
	buffers
	lifecycle
	mu      sync.Mutex
	display capture.Display
	target  image.Point
}

// Prepare はOSの同意後に寸法だけを登録します。
func (s *Stream) Prepare(width, height int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.done != nil || width <= 0 || height <= 0 || width > 8192 || height > 8192 {
		return false
	}

	s.display = capture.Display{ID: 1, Bounds: image.Rect(0, 0, width, height)}
	s.target = s.display.Bounds.Size()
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

	s.started, s.updated = false, false
	s.compression = nil
	s.latest, s.reading = nil, nil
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

// Publish は Image.close の前に行末の余白を除いて画素をコピーする。
func (s *Stream) Publish(pixels []byte, stride int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.publish(pixels, stride)
}

func (s *Stream) publish(pixels []byte, stride int) bool {
	bounds := image.Rectangle{Max: s.target}
	const pixelBytes = 4

	width, height := bounds.Dx()*pixelBytes, bounds.Dy()
	if !s.started || stride < width || stride > 1<<26 || int64(stride)*int64(height-1)+int64(width) > int64(len(pixels)) {
		return false
	}

	if s.latest == nil {
		s.latest = image.NewRGBA(bounds)
	}

	for y := range height {
		copy(s.latest.Pix[y*width:(y+1)*width], pixels[y*stride:y*stride+width])
	}

	s.updated = true
	if s.ready != nil {
		close(s.ready)
		s.ready = nil
	}

	return true
}

// Frame の返す画像は送信側が次の画像を要求するまで書き換えない。
func (s *Stream) Frame(d capture.Display) *image.RGBA {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started || s.display != d {
		return nil
	}

	if s.updated {
		s.updated = false
		s.reading, s.latest = s.latest, s.reading
	}

	return s.reading
}

func (s *Stream) Refresh() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.compression != nil {
		s.compression.refresh()
	}
}
