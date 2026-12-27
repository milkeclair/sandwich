package mobile

import "image"

type Gesture struct {
	Kind        string
	X, Y, Delta int
	Key         *Stroke
}

type Pointer struct {
	position image.Point
	held     bool
	pending  []Gesture
}

const wheelUnit = 120

func (p *Pointer) Move(at image.Point) bool {
	p.position = at
	if !p.held {
		return true
	}
	return p.push(Gesture{Kind: "move", X: at.X, Y: at.Y})
}

func (p *Pointer) Button(at image.Point, down bool) bool {
	if p.held == down {
		return true
	}
	p.position = at
	p.held = down
	kind := "up"
	if down {
		kind = "down"
	}
	return p.push(Gesture{Kind: kind, X: at.X, Y: at.Y})
}

func (p *Pointer) Wheel(delta int) bool {
	if p.held || delta == 0 || delta < -wheelUnit || delta > wheelUnit {
		return true
	}
	return p.push(Gesture{Kind: "wheel", X: p.position.X, Y: p.position.Y, Delta: delta})
}

func (p *Pointer) Key(stroke *Stroke) bool {
	return stroke == nil || p.push(Gesture{Kind: "key", Key: stroke})
}

func (p *Pointer) push(item Gesture) bool {
	const limit = 32
	count := len(p.pending)
	if count > 0 {
		last := &p.pending[count-1]
		if item.Kind == "move" && last.Kind == "move" {
			*last = item
			return true
		}
		if item.Kind == "wheel" && last.Kind == "wheel" && item.Delta*last.Delta > 0 {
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
