//go:build freerdp && cgo

package viewer

import "encoding/json"

// Handle はWailsから別々のgoroutineで届く操作を送信順に戻す。
func (p *Panel) Handle(raw string) {
	var msg action
	if len(raw) > maxControl || json.Unmarshal([]byte(raw), &msg) != nil || msg.ID != p.id {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// 通信終了の直後でも、移行判定までに届いた手動切断を優先する。
	if msg.Kind == "stop" {
		p.abort()
	} else if !p.closed {
		p.enqueue(msg)
	}
}

func (p *Panel) abort() {
	p.shown = 0
	p.stop()
}

func (p *Panel) enqueue(msg action) {
	if msg.Seq < p.next {
		return
	}

	if msg.Seq-p.next >= inputWindow {
		p.abort()

		return
	}

	if _, exists := p.pending[msg.Seq]; exists {
		return
	}

	p.pending[msg.Seq] = msg
	for {
		item, ok := p.pending[p.next]
		if !ok {
			return
		}

		delete(p.pending, p.next)
		p.next++
		p.apply(item)

		if p.closed {
			return
		}
	}
}

func (p *Panel) apply(msg action) {
	switch msg.Kind {
	case "next":
		select {
		case p.request <- struct{}{}:
		default:
		}
	case "shown":
		if msg.Generation == p.sent {
			p.shown = p.sent
		}
	case "signin":
		if p.signIn == nil || p.shown == 0 || msg.Generation != p.shown || p.shown != p.sent || msg.SignIn == nil || !msg.SignIn.Valid() {
			return
		}

		select {
		case p.signIn <- *msg.SignIn:
		default:
			p.abort()
		}
	case "move", "button", "key", "wheel", "reset":
		if p.signIn != nil || p.shown == 0 || msg.Generation != p.shown || p.shown != p.sent {
			return
		}

		select {
		case p.inputs <- Command{Generation: msg.Generation, Event: msg.Event}:
		default:
			// 解放だけを落とすとキーが押されたままになる。
			p.abort()
		}
	}
}
