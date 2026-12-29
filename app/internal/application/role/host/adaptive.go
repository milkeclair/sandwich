package host

import "time"

type workload struct {
	busy     time.Duration
	finished time.Time
}

type pressure struct {
	workload
	start      time.Time
	frames     int
	idle       int
	slow, fast int
	rendered   *int
}

func (p *pressure) record(duration time.Duration) {
	p.frames++
	p.busy += duration
}

type quality struct {
	bps  int
	fps  int
	size resolution
}

// 自動変更の確定は操作側が世代を進めてから。送信中に勝手に寸法を変えると旧画面の入力が残る。
func (p *pressure) suggest(now time.Time, setting quality) int {
	fps, size := setting.fps, setting.size

	span := now.Sub(p.start)
	if size.fixed || p.start.IsZero() || span < time.Second || span >= 2*time.Second {
		*p = pressure{start: now}

		return size.limit
	}

	const low, high, spare = 0.85, 0.90, 0.65

	ratio := float64(p.frames+p.idle) / (span.Seconds() * float64(fps))
	if p.rendered != nil && p.idle == 0 {
		// 送信が追いついているのに操作側の描画だけが30fps前後のとき、
		// 解像度を落としても描画周期は改善せず、文字だけが潰れる。
		ratio = min(ratio, float64(*p.rendered)/float64(min(fps, normalFPS)))
	}

	p.rendered = nil
	if ratio < low {
		p.slow++
		p.fast = 0
	} else if ratio >= high && p.busy.Seconds() < span.Seconds()*spare {
		p.fast++
		p.slow = 0
	} else {
		p.fast, p.slow = 0, 0
	}

	p.start, p.frames, p.busy, p.idle = now, 0, 0, 0

	return p.choose(setting, ratio)
}

func (p *pressure) choose(setting quality, ratio float64) int {
	size := setting.size
	// 目標の半分しか送れないときは、短い揺らぎを除いた2区間で下げる。
	const severe = 0.55

	const lowerAfter, raiseAfter = 3, 6
	if p.slow >= lowerAfter || (p.slow >= 2 && ratio < severe) {
		p.slow = 0

		return size.lower()
	}

	const highRate = 20_000_000
	if p.fast >= raiseAfter || (setting.bps >= highRate && p.fast >= 5) {
		p.fast = 0

		return size.higher()
	}

	return size.limit
}

// 前の送出と次の圧縮が重なった時間を二重に集計しない。
func (p *pressure) recordFrame(start, end time.Time) {
	if start.Before(p.finished) {
		start = p.finished
	}

	p.finished = end
	p.record(end.Sub(start))
}
