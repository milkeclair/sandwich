package projection

import (
	"image"
	"testing"
	"testing/synctest"
)

func TestPhysicalBounds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		defer s.Stop()
		s.Request(image.Pt(1, 1))
		if s.Screens()[0].Bounds.Dy() != 2 {
			t.Fatal("入力範囲が縮小された")
		}
	})
}

func TestObsoleteImage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		defer s.Stop()
		s.Request(image.Pt(1, 1))
		s.PublishSize(make([]byte, 8), 4, image.Pt(1, 2))
		if s.Frame(s.Screens()[0]) != nil {
			t.Fatal("旧画像を新しい解像度で読んだ")
		}
	})
}

func TestNativeSize(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		defer s.Stop()
		screen := s.Screens()[0]
		s.Request(image.Pt(1, 1))
		s.PublishSize(make([]byte, 4), 4, image.Pt(1, 1))
		s.Request(screen.Bounds.Size())
		s.PublishSize(make([]byte, 8), 4, image.Pt(1, 2))
		if frame := s.Frame(screen); frame == nil || frame.Rect != screen.Bounds {
			t.Fatal("原寸に戻せない")
		}
	})
}

func TestScaledImage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := active(t)
		defer s.Stop()
		s.Request(image.Pt(1, 1))
		s.PublishSize(make([]byte, 4), 4, image.Pt(1, 1))
		if frame := s.Frame(s.Screens()[0]); frame == nil || len(frame.Pix) != 4 {
			t.Fatal("縮小前のバッファが残っています")
		}
	})
}
