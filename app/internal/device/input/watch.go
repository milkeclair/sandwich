package input

import "time"

func (g *Gate) watch(session string) {
	ticker := time.NewTicker(watchInterval)
	defer ticker.Stop()

	for range ticker.C {
		g.mu.Lock()
		if g.active != session {
			g.mu.Unlock()

			return
		}

		safe := g.driver.safe()
		late := time.Now().After(g.deadline)

		g.expired = safe && late
		if !safe || g.expired {
			reply := g.reply
			g.close()
			g.mu.Unlock()
			respond(reply, permission{ID: session, DesktopLost: !safe && !late})

			return
		}

		if g.admin != nil && !g.admin.approved() {
			g.disarmAdministrative()
		}

		g.mu.Unlock()
	}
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
	g.reply = nil
}

// Stop は押下状態を解放し、以後の要求を拒否します。
func (g *Gate) Stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopped = true
	g.close()
}
