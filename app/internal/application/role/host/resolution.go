package host

import "image"

type resolution struct {
	limit  int
	pixels image.Point
}

func validLimit(limit int) bool {
	switch limit {
	case 0, 480, 720, 900, 1080, 1440, 2160:
		return true
	default:
		return false
	}
}
