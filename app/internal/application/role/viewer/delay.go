package viewer

import "time"

// 150msの並べ替え期間に60fpsで届く約9枚と、その前後だけを保持する。
// 欠けたフレームには取り出し通知が来ないため、開始時刻を残し続けない。
const historySize = 16

type frameStart struct {
	stamp uint32
	at    time.Time
}

type arrivals struct {
	recent [historySize]frameStart
	next   int
}

func (a *arrivals) observe(stamp uint32) {
	for i := range a.recent {
		if a.recent[i].stamp == stamp && !a.recent[i].at.IsZero() {
			return
		}
	}

	a.recent[a.next] = frameStart{stamp: stamp, at: time.Now()}
	a.next = (a.next + 1) % len(a.recent)
}

func (a *arrivals) take(stamp uint32) time.Time {
	for i, entry := range a.recent {
		if entry.stamp == stamp && !entry.at.IsZero() {
			a.recent[i] = frameStart{}

			return entry.at
		}
	}

	return time.Time{}
}
