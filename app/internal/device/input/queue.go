package input

import "time"

// Wails は受信ごとに goroutine を起動するため、到着順に実行すると解放が押下に先行し得る。
func (g *Gate) ordered(event Event) bool {
	if event.Seq < g.next || event.Seq-g.next >= 32 {
		return false
	}

	g.moves.add(event.Kind, "moveGate")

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
		switch item.event.Kind {
		case aliveEvent, "reset", focusEvent, SuspendEvent:
		default:
			g.moves.add(item.event.Kind, "moveRouteDrop")

			return true
		}
	}

	// 順番待ちの入力は受信時と異なる画面で実行される可能性がある。
	if item.event.Seq != receivedSeq {
		if !g.driver.safe() {
			return false
		}

		if !sameManagerTarget(item.target, g.administrativeTarget(item.event)) {
			g.moves.add(item.event.Kind, "moveTargetDrop")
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
	case SuspendEvent:
		g.disarmAdministrative()
		g.driver.release()

		return true
	case "reset":
		g.releaseInput()

		return true
	case focusEvent:
		return g.changeFocus(msg)
	case keyEvent, moveEvent, buttonEvent, wheelEvent:
		return g.applyInput(msg, target)
	}

	return false
}

func (g *Gate) releaseInput() {
	g.driver.release()

	if g.admin != nil {
		g.admin.routed = false
		g.route++
	}
}

func (g *Gate) changeFocus(msg Event) bool {
	if msg.Monitor == 0 {
		return true
	}

	if g.admin != nil {
		g.releaseInput()
		g.admin.monitor = msg.Monitor
	}

	return g.driver.foreground() == msg.Monitor || g.driver.apply(msg)
}

func (g *Gate) applyInput(msg Event, target *managerTarget) bool {
	if g.admin != nil && g.admin.monitor != 0 && msg.Monitor != g.admin.monitor {
		g.moves.add(msg.Kind, "moveMonitorDrop")
		g.releaseInput()

		return true
	}

	if g.admin != nil && g.admin.monitor != 0 && g.driver.foreground() != g.admin.monitor {
		return g.applyFocusPointer(msg)
	}

	// OSがフォーカス移動を拒否した場合も、前の画面への入力を防ぐ。
	if msg.Kind == keyEvent && msg.Down && (msg.Monitor == 0 || g.driver.foreground() != msg.Monitor) {
		g.releaseInput()

		return true
	}

	return g.relay(msg, target) || g.driver.apply(msg)
}

type focusPointer interface {
	applyFocusPointer(Event) bool
}

func (g *Gate) applyFocusPointer(msg Event) bool {
	pointer, ok := g.driver.(focusPointer)
	if !ok || msg.Relative || (msg.Kind != moveEvent && msg.Kind != buttonEvent) {
		g.moves.add(msg.Kind, "moveFocusDrop")
		g.releaseInput()

		return true
	}

	g.moves.add(msg.Kind, "moveFocusWait")

	return pointer.applyFocusPointer(msg)
}
