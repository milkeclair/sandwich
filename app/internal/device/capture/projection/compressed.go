package projection

import (
	"image"
	"sync/atomic"
)

type Format struct {
	Size     image.Point
	FPS, BPS int
}

type Plan struct {
	Format
	Revision uint32
	Refresh  bool
}

type compressed struct {
	Plan
	waiting bool
	queue   [][]byte
}

// 画面を作り直した後に旧 Surface のデータを受理しない。
var revisions atomic.Uint32

func (s *Stream) SelectAV1(format Format) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started || s.compression == nil {
		return false
	}

	s.compression.replace(format)

	return true
}

func (encoder *compressed) replace(format Format) {
	*encoder = compressed{Format: format, Revision: revisions.Add(1), waiting: true}
}

func (s *Stream) Encoded(format Format) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()

	encoder := s.compression
	if !s.started || encoder == nil || encoder.Revision == 0 {
		return nil
	}

	if encoder.Size != format.Size || encoder.FPS != format.FPS {
		encoder.replace(format)
	} else {
		encoder.BPS = format.BPS
	}

	if len(encoder.queue) == 0 {
		return []byte{}
	}

	payload := encoder.queue[0]
	encoder.queue[0] = nil
	encoder.queue = encoder.queue[1:]

	return payload
}

func (s *Stream) Refresh() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.compression != nil {
		s.compression.refresh()
	}
}

func (encoder *compressed) refresh() {
	encoder.Refresh = true
	encoder.waiting = true
	encoder.queue = nil
}
