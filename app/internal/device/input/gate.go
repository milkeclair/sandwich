package input

import (
	"encoding/json"
	"sync"
	"time"
)

const (
	keyEvent    = "key"
	buttonEvent = "button"
)

type order struct {
	ID  string
	Seq int
}

type action struct {
	X, Y int
	Code string
	Down bool
}

// Event は同じ接続内で順序付けられた操作です。
type Event struct {
	order
	action
	Kind    string
	Monitor uint32
}
type device interface {
	safe() bool
	foreground() uint32
	apply(Event) bool
	release()
}

type sequence struct {
	queue    map[int]Event
	next     int
	deadline time.Time
	expired  bool
}

type ownership struct {
	blocked string
	active  string
	stopped bool
}

// Gate は承認済み接続の入力を処理し、通信が途切れると押下を解除します。
type Gate struct {
	sequence
	ownership
	mu     sync.Mutex
	driver device
	reply  func(string)
}

const (
	inputTimeout  = 4 * time.Second
	watchInterval = 80 * time.Millisecond
)

// New はホストの入力権限を確認する前の状態で作成します。
func New() *Gate { return &Gate{driver: newDevice()} }

func respond(reply func(string), id string, ok bool) {
	payload, _ := json.Marshal(map[string]any{"id": id, "enabled": ok})
	reply(string(payload))
}

// Receive は許可中の接続に属する入力だけを順番に反映します。
func (g *Gate) Receive(raw string, reply func(string)) {
	var msg Event
	if len(raw) > 512 || json.Unmarshal([]byte(raw), &msg) != nil || len(msg.ID) != 36 {
		return
	}

	g.mu.Lock()
	if msg.Kind == "allow" && msg.Seq == 0 && !g.stopped && g.active == "" {
		g.blocked = ""
		if g.driver.safe() {
			g.expired = false
			g.active = msg.ID
			g.next = 1
			g.queue = make(map[int]Event)
			g.reply = reply
			g.deadline = time.Now().Add(inputTimeout)
			go g.watch(msg.ID)
		} else {
			g.blocked = "画面収録・操作権限と画面ロックを確認してください。"
			if device, ok := g.driver.(interface{ blockReason() string }); ok {
				g.blocked = device.blockReason()
			}
		}

		enabled := g.active == msg.ID
		g.mu.Unlock()
		respond(reply, msg.ID, enabled)

		return
	}

	if g.active != msg.ID {
		g.mu.Unlock()

		return
	}

	safe := g.driver.safe()

	g.expired = msg.Kind != "stop" && safe && time.Now().After(g.deadline)
	if msg.Kind == "stop" || g.expired || !safe || !g.ordered(msg) {
		g.close()
		g.mu.Unlock()
		respond(reply, msg.ID, false)

		return
	}

	g.mu.Unlock()
}

// Wails は受信ごとに goroutine を起動するため、到着順に実行すると解放が押下に先行し得る。
func (g *Gate) ordered(event Event) bool {
	if event.Seq < g.next || event.Seq-g.next >= 32 {
		return false
	}

	g.queue[event.Seq] = event
	for {
		item, ok := g.queue[g.next]
		if !ok {
			return true
		}

		// 順番待ちの入力は受信時と異なる画面で実行される可能性がある。
		if item.Seq != event.Seq && !g.driver.safe() {
			return false
		}

		delete(g.queue, g.next)

		g.next++
		if !g.process(item) {
			return false
		}
	}
}

func (g *Gate) process(msg Event) bool {
	switch msg.Kind {
	case "alive":
		g.deadline = time.Now().Add(inputTimeout)

		return true
	case "reset":
		g.driver.release()

		return true
	case "focus":
		if msg.Monitor != 0 && g.driver.foreground() != msg.Monitor {
			return g.driver.apply(msg)
		}

		return true
	case keyEvent:
		// OSがフォーカス移動を拒否した場合も、前の画面への入力を防ぐ。
		if msg.Down && (msg.Monitor == 0 || g.driver.foreground() != msg.Monitor) {
			g.driver.release()

			return true
		}

		return g.driver.apply(msg)
	case "move", buttonEvent, "wheel":
		return g.driver.apply(msg)
	}

	return false
}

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

		g.expired = safe && time.Now().After(g.deadline)
		if !safe || g.expired {
			reply := g.reply
			g.close()
			g.mu.Unlock()
			respond(reply, session, false)

			return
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
