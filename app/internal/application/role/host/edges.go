package host

import "image"

// 隣の画面の原点は、共有する辺に沿った現在の画面からの相対位置で表す。
type edge struct {
	Side   string `json:"side"`
	Screen int    `json:"screen"`
	Span   int    `json:"span"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

func (s selection) edges() []edge {
	var edges []edge
	if len(s.Layout) <= 1 {
		return edges
	}

	active := s.Layout[s.Index]

	current := active.Placement()

	for index, display := range s.Layout {
		if index == s.Index || current.Empty() || display.Bounds.Empty() {
			continue
		}

		if active.Portal.Desktop.Empty() != display.Portal.Desktop.Empty() {
			continue
		}

		next := display.Placement()

		side := adjacent(current, next)
		if side == "" {
			continue
		}

		item := edge{Side: side, Screen: index, Span: current.Dy(), Offset: next.Min.Y - current.Min.Y, Length: next.Dy()}

		if side == "top" || side == "bottom" {
			item.Span, item.Offset, item.Length = current.Dx(), next.Min.X-current.Min.X, next.Dx()
		}

		edges = append(edges, item)
	}

	return edges
}

func adjacent(current, next image.Rectangle) string {
	if current.Min.Y < next.Max.Y && next.Min.Y < current.Max.Y {
		if near(current.Max.X, next.Min.X) {
			return "right"
		}

		if near(next.Max.X, current.Min.X) {
			return "left"
		}
	}

	if current.Min.X < next.Max.X && next.Min.X < current.Max.X {
		if near(current.Max.Y, next.Min.Y) {
			return "bottom"
		}

		if near(next.Max.Y, current.Min.Y) {
			return "top"
		}
	}

	return ""
}

// OSの配置上の小さな隙間だけを許容し、重なるモニターには移動しない。
func near(end, start int) bool {
	const maxGap = 16

	return start >= end && start-end <= maxGap
}
