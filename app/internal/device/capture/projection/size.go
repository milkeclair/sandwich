package projection

import "image"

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
