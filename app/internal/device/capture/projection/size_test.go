package projection

import (
	"image"
	"testing"
	"testing/synctest"
)

func TestPhysicalBounds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := active(t)
		defer stream.Stop()
		stream.Request(image.Pt(1, 1))

		if stream.Screens()[0].Bounds.Dy() != 2 {
			t.Fatal("入力範囲が縮小された")
		}
	})
}

func TestObsoleteImage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := active(t)
		defer stream.Stop()
		stream.Request(image.Pt(1, 1))
		stream.PublishSize(make([]byte, 8), Plane{Stride: 4, Size: image.Pt(1, 2)})

		if stream.Frame(stream.Screens()[0]) != nil {
			t.Fatal("旧画像を新しい解像度で読んだ")
		}
	})
}

func TestNativeSize(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := active(t)
		defer stream.Stop()
		screen := stream.Screens()[0]
		stream.Request(image.Pt(1, 1))
		stream.PublishSize(make([]byte, 4), Plane{Stride: 4, Size: image.Pt(1, 1)})
		stream.Request(screen.Bounds.Size())
		stream.PublishSize(make([]byte, 8), Plane{Stride: 4, Size: image.Pt(1, 2)})

		if frame := stream.Frame(screen); frame == nil || frame.Rect != screen.Bounds {
			t.Fatal("原寸に戻せない")
		}
	})
}

func TestScaledImage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stream := active(t)
		defer stream.Stop()
		stream.Request(image.Pt(1, 1))
		stream.PublishSize(make([]byte, 4), Plane{Stride: 4, Size: image.Pt(1, 1)})

		if frame := stream.Frame(stream.Screens()[0]); frame == nil || len(frame.Pix) != 4 {
			t.Fatal("縮小前のバッファが残っています")
		}
	})
}
