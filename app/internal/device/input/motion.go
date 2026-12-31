package input

import "maps"

// Gate のロック内でだけ更新する。位置やウィンドウ情報は保持しない。
type motionCounts map[string]int64

type motionObserver interface{ observeMoves(motionCounts) }

func (g *Gate) MeasureMoves(enabled bool) {
	g.mu.Lock()
	defer g.mu.Unlock()

	var counts motionCounts
	if enabled {
		counts = motionCounts{"moveGate": 0}
	}

	g.setMoves(counts)
}

func (g *Gate) setMoves(counts motionCounts) {
	g.moves = counts
	if observer, ok := g.driver.(motionObserver); ok {
		observer.observeMoves(counts)
	}
}

func (g *Gate) ReportMoves(report map[string]int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	maps.Copy(report, g.moves)
}

func (counts motionCounts) add(kind, field string) {
	if counts != nil && kind == moveEvent {
		counts[field]++
	}
}
