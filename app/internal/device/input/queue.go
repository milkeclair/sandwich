package input

import "time"

// Wails は受信ごとに goroutine を起動するため、到着順に実行すると解放が押下に先行し得る。
func (g *Gate) ordered(event Event) bool {
	if event.Seq < g.next || event.Seq-g.next >= 32 {
		return false
	}

	g.queue[event.Seq] = queuedInput{event: event, route: g.route, target: g.administrativeTarget(event)}
	for {
		item, ok := g.queue[g.next]
		if !ok {
			return true
		}

		delete(g.queue, g.next)

		g.next++

		if !g.applyQueued(item, event.Seq) {
			return false
		}
	}
}

func (g *Gate) applyQueued(item queuedInput, receivedSeq int) bool {
	if item.route != g.route {
		return true
	}

	// 順番待ちの入力は受信時と異なる画面で実行される可能性がある。
	if item.event.Seq != receivedSeq {
		if !g.driver.safe() {
			return false
		}

		if !sameManagerTarget(item.target, g.administrativeTarget(item.event)) {
			g.driver.release()

			return true
		}
	}

	return g.process(item.event, item.target)
}

func sameManagerTarget(expected, current *managerTarget) bool {
	if expected == nil || current == nil {
		return expected == current
	}

	return *expected == *current
}

func (g *Gate) process(msg Event, target *managerTarget) bool {
	switch msg.Kind {
	case aliveEvent:
		g.deadline = time.Now().Add(inputTimeout)
		g.relay(msg, nil)

		return true
	case "reset":
		g.disarmAdministrative()
		g.driver.release()

		return true
	case "focus":
		if msg.Monitor != 0 && g.driver.foreground() != msg.Monitor {
			g.disarmAdministrative()

			return g.driver.apply(msg)
		}

		return true
	case keyEvent:
		return g.applyKey(msg, target)
	case moveEvent, buttonEvent, wheelEvent:
		return g.relay(msg, target) || g.driver.apply(msg)
	}

	return false
}

func (g *Gate) applyKey(msg Event, target *managerTarget) bool {
	// OSがフォーカス移動を拒否した場合も、前の画面への入力を防ぐ。
	if msg.Down && (msg.Monitor == 0 || g.driver.foreground() != msg.Monitor) {
		g.disarmAdministrative()
		g.driver.release()

		return true
	}

	return g.relay(msg, target) || g.driver.apply(msg)
}
