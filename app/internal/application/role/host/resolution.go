package host

import (
	"image"
	"slices"
)

type resolution struct {
	fixed    bool
	limit    int
	original int
	pixels   image.Point
}

var levels = []int{480, 720, 900, 1080, 1440, 2160}

func validLimit(limit int) bool { return limit == 0 || slices.Contains(levels, limit) }

func (s resolution) lower() int {
	for _, level := range slices.Backward(levels) {
		if level < min(s.pixels.X, s.pixels.Y) {
			return level
		}
	}

	return s.limit
}

func (s resolution) higher() int {
	if s.limit == 0 {
		return 0
	}

	for _, limit := range levels {
		if limit > s.limit && limit < s.original {
			return limit
		}
	}

	return 0
}

func fit(size image.Point, limit int) image.Point {
	short := min(size.X, size.Y)
	if limit <= 0 || short <= limit {
		return size
	}

	return image.Pt((size.X*limit+short/2)/short, (size.Y*limit+short/2)/short)
}
