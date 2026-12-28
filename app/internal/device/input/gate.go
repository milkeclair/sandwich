package input

import (
	"encoding/json"
	"sync"
	"time"
)

const (
	keyEvent    = "key"
	buttonEvent = "button"
	aliveEvent  = "alive"
	stopEvent   = "stop"
	moveEvent   = "move"
	wheelEvent  = "wheel"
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
	queue    map[int]queuedInput
	next     int
	deadline time.Time
	expired  bool
}

type queuedInput struct {
	event  Event
	route  uint64
	target *managerTarget
}

type ownership struct {
	blocked string
	active  string
	lost    string
	stopped bool
}

// Gate は承認済み接続の入力を処理し、通信が途切れると押下を解除します。
type Gate struct {
	sequence
	ownership
	mu     sync.Mutex
	driver device
	reply  func(string)
	admin  *administrativeRelay
	route  uint64
}

const (
	inputTimeout  = 4 * time.Second
	watchInterval = 80 * time.Millisecond
)

// New はホストの入力権限を確認する前の状態で作成します。
func New() *Gate { return &Gate{driver: newDevice()} }

type permission struct {
	Enabled     bool   `json:"enabled"`
	ID          string `json:"id"`
	DesktopLost bool   `json:"desktopLost,omitempty"`
}

func respond(reply func(string), status permission) {
	payload, _ := json.Marshal(status)
	reply(string(payload))
}

// Receive は許可中の接続に属する入力だけを順番に反映します。
func (g *Gate) Receive(raw string, reply func(string)) {
	var msg Event
	if len(raw) > 512 || json.Unmarshal([]byte(raw), &msg) != nil || len(msg.ID) != 36 {
		return
	}

	if status, send := g.receive(msg, reply); send {
		respond(reply, status)
	}
}

func (g *Gate) receive(msg Event, reply func(string)) (permission, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if msg.Kind == "allow" && msg.Seq == 0 && !g.stopped && g.active == "" {
		return permission{ID: msg.ID, Enabled: g.allow(msg.ID, reply)}, true
	}

	if g.active != msg.ID {
		return permission{}, false
	}

	return g.receiveActive(msg)
}

func (g *Gate) receiveActive(msg Event) (permission, bool) {
	safe := g.driver.safe()
	late := time.Now().After(g.deadline)

	g.expired = msg.Kind != stopEvent && safe && late
	if msg.Kind != stopEvent && !g.expired && safe && g.ordered(msg) {
		return permission{}, false
	}

	lost := msg.Kind != stopEvent && !safe && !late
	g.close()

	if lost {
		g.lost = msg.ID
	}

	return permission{ID: msg.ID, DesktopLost: lost}, true
}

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

func (g *Gate) allow(session string, reply func(string)) bool {
	g.blocked = ""

	g.lost = ""
	if g.driver.safe() {
		g.expired = false
		g.active = session
		g.next = 1
		g.queue = make(map[int]queuedInput)
		g.reply = reply
		g.deadline = time.Now().Add(inputTimeout)
		go g.watch(session)
	} else {
		g.blocked = "画面収録・操作権限と画面ロックを確認してください。"
		if device, ok := g.driver.(interface{ blockReason() string }); ok {
			g.blocked = device.blockReason()
		}
	}

	return g.active == session
}
