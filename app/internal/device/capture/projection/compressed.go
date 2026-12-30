package projection

import (
	"image"
	"sync/atomic"
)

type Format struct {
	Size     image.Point
	FPS, BPS int
}

type Plan struct {
	Format
	Revision uint32
	Refresh  bool
}

type compressed struct {
	Plan
	waiting bool
	queue   [][]byte
}

// 画面を作り直した後に旧 Surface のデータを受理しない。
var revisions atomic.Uint32

type Packet struct {
	Revision uint32
	Data     []byte
	Key      bool
}

func (encoder *compressed) replace(format Format) {
	next := Plan{Format: format, Revision: revisions.Add(1)}
	*encoder = compressed{Plan: next, waiting: true}
}

func (encoder *compressed) refresh() {
	encoder.Refresh = true
	encoder.waiting = true
	encoder.queue = nil
}
