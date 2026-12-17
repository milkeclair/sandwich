package capture

import "image"

type Display struct {
	ID     uint32
	Bounds image.Rectangle
}
type Layout []Display

func (l Layout) Desktop() image.Rectangle {
	var r image.Rectangle
	for _, d := range l {
		r = r.Union(d.Bounds)
	}
	return r
}

func (l Layout) Point(index, x, y int) (image.Point, bool) {
	if index < 0 || index >= len(l) || x < 0 || y < 0 || x > 65535 || y > 65535 {
		return image.Point{}, false
	}
	r := l[index].Bounds
	if r.Empty() {
		return image.Point{}, false
	}
	return r.Min.Add(image.Pt((x*(r.Dx()-1)+32767)/65535, (y*(r.Dy()-1)+32767)/65535)), true
}
