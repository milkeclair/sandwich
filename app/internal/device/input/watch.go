package input

import "time"

func (g *Gate) watch(session string) {
	ticker := time.NewTicker(watchInterval)
	defer ticker.Stop()

	for range ticker.C {
		if !g.checkDesktop(session) {
			return
		}
	}
}

// CheckDesktop confirms the active input scope immediately when video capture stops.
func (g *Gate) CheckDesktop(session string) bool {
	g.checkDesktop(session)

	g.mu.Lock()
	defer g.mu.Unlock()

	return !g.stopped && session != "" && g.lost == session
}

func (g *Gate) checkDesktop(session string) bool {
	g.mu.Lock()
	if g.active != session || session == "" {
		g.mu.Unlock()

		return false
	}

	safe := g.driver.safe()
	late := time.Now().After(g.deadline)

	g.expired = safe && late
	if !safe || g.expired {
		reply := g.reply
		g.close()

		lost := !safe && !late
		if lost {
			g.lost = session
		}

		g.mu.Unlock()
		respond(reply, permission{ID: session, DesktopLost: lost})

		return false
	}

	if g.admin != nil && !g.admin.approved() {
		g.disarmAdministrative()
	}

	g.mu.Unlock()

	return true
}

// BlockReason は共有開始時の検査結果をホストの画面にだけ表示するために返します。
func (g *Gate) BlockReason() string {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.blocked
}

// TimedOut は操作側の生存通知が期限内に届かなかった場合だけ真を返す。
func (g *Gate) TimedOut() bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.expired
}

func (g *Gate) close() {
	g.disarmAdministrative()
	g.driver.release()
	g.active = ""
	g.queue = nil
	g.setMoves(nil)
	g.reply = nil
}

// Stop は押下状態を解放し、以後の要求を拒否します。
func (g *Gate) Stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopped = true
	g.close()
}
