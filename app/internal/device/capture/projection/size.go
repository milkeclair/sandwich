package projection

import (
	"bytes"
	"image"
)

// Request は仮想ディスプレイだけを縮小する。入力座標は端末の画面寸法を使う。
func (s *Stream) Request(size image.Point) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started || size.X < 1 || size.Y < 1 || size.X > s.display.Bounds.Dx() || size.Y > s.display.Bounds.Dy() {
		return false
	}

	if size != s.target {
		s.target = size
		s.buffers = buffers{}
		s.updated = false
	}

	return true
}

func (s *Stream) Target() image.Point {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return image.Point{}
	}

	return s.target
}

func (s *Stream) Available() (ready, changed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.reading != nil || s.updated, s.updated
}

type Plane struct {
	Size   image.Point
	Stride int
}

func (s *Stream) PublishSize(pixels []byte, plane Plane) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 古い Surface の最終フレームは新しい寸法で解釈しない。
	if plane.Size != s.target {
		return s.started
	}

	return s.publish(pixels, plane.Stride)
}

// Offer はハードウェアで実際に初期化できた場合だけ呼ばれる。
func (s *Stream) Offer() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.done != nil && !s.started {
		s.compression = new(compressed)
	}
}

func (s *Stream) SelectAV1(format Format) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started || s.compression == nil {
		return false
	}

	s.compression.replace(format)

	return true
}

// Settings は同じ再送要求を複数回渡さない。
func (s *Stream) Settings() Plan {
	s.mu.Lock()
	defer s.mu.Unlock()

	encoder := s.compression
	if !s.started || encoder == nil {
		return Plan{}
	}

	plan := encoder.Plan
	encoder.Refresh = false

	return plan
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

func (s *Stream) PublishEncoded(frame Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()

	encoder := s.compression
	if !s.started || encoder == nil || frame.Revision == 0 || frame.Revision != encoder.Revision {
		return
	}

	const maxBytes = 1 << 24
	const pending = 3

	if len(frame.Data) == 0 || len(frame.Data) > maxBytes {
		encoder.refresh()

		return
	}

	if frame.Key {
		encoder.queue = nil
		encoder.waiting = false
		encoder.Refresh = false
	} else if len(encoder.queue) >= pending {
		// 差分を途中から送ると壊れるため、次の独立画像まで待つ。
		encoder.refresh()
	}

	if encoder.waiting {
		return
	}

	encoder.queue = append(encoder.queue, bytes.Clone(frame.Data))

	if s.ready != nil {
		close(s.ready)
		s.ready = nil
	}
}
