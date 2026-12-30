package mobile

import (
	"encoding/base64"
	"image"
)

type coordinates struct{ X, Y, Delta int }

type Gesture struct {
	Kind string
	coordinates
	Text string `json:",omitempty"`
	Key  *Stroke
}

type Pointer struct {
	position image.Point
	held     bool
	pending  []Gesture
}

const (
	wheelUnit = 120
	moveKind  = "move"
	wheelKind = "wheel"
)

func (p *Pointer) Move(point image.Point) bool {
	p.position = point
	if !p.held {
		return true
	}

	return p.push(Gesture{Kind: moveKind, X: point.X, Y: point.Y})
}

func (p *Pointer) Button(point image.Point, down bool) bool {
	if p.held == down {
		return true
	}

	p.position = point
	p.held = down

	kind := "up"
	if down {
		kind = "down"
	}

	return p.push(Gesture{Kind: kind, X: point.X, Y: point.Y})
}

func (p *Pointer) Hold(point image.Point) bool {
	return p.held || p.push(Gesture{Kind: "hold", X: point.X, Y: point.Y})
}

func (p *Pointer) Wheel(delta int) bool {
	if p.held || delta == 0 || delta < -wheelUnit || delta > wheelUnit {
		return true
	}

	return p.push(Gesture{Kind: wheelKind, X: p.position.X, Y: p.position.Y, Delta: delta})
}

// Paste はタップと同じ順序で届ける。JNI を通るため絵文字も ASCII に変換する。
func (p *Pointer) Paste(value string) bool {
	return p.push(Gesture{Kind: "clipboard", Text: base64.StdEncoding.EncodeToString([]byte(value))})
}

func (p *Pointer) Key(stroke *Stroke) bool {
	return stroke == nil || p.push(Gesture{Kind: "key", Key: stroke})
}

func (p *Pointer) push(item Gesture) bool {
	const limit = 32

	count := len(p.pending)
	if count > 0 {
		last := &p.pending[count-1]
		if item.Kind == moveKind && last.Kind == moveKind {
			*last = item

			return true
		}

		if item.Kind == wheelKind && last.Kind == wheelKind && item.Delta*last.Delta > 0 {
			const maximum = 3 * wheelUnit
			item.Delta = max(-maximum, min(maximum, last.Delta+item.Delta))
			*last = item

			return true
		}
	}

	if count >= limit {
		return false
	}

	p.pending = append(p.pending, item)

	return true
}

func (p *Pointer) Next() (Gesture, bool) {
	if len(p.pending) == 0 {
		return Gesture{}, false
	}

	item := p.pending[0]
	p.pending = p.pending[1:]

	return item, true
}

func (p *Pointer) Reset() {
	*p = Pointer{pending: []Gesture{{Kind: "reset"}}}
}
