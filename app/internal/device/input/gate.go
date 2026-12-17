package input

import (
	"encoding/json"
	"sync"
	"time"
)

type Event struct {
	Kind string
	ID   string
	Seq  int
	X, Y int
	Code string
	Down bool
}
type device interface {
	confirm() bool
	safe() bool
	apply(Event) bool
	release()
}
type Gate struct {
	mu              sync.Mutex
	driver          device
	queue           map[int]Event
	pending, active string
	next            int
	deadline        time.Time
	stopped         bool
	reply           func(string)
}

func New() *Gate { return &Gate{driver: newDevice()} }
func respond(reply func(string), id string, ok bool) {
	data, _ := json.Marshal(map[string]any{"id": id, "enabled": ok})
	reply(string(data))
}
func (g *Gate) Receive(raw string, reply func(string)) {
	var e Event
	if len(raw) > 512 || json.Unmarshal([]byte(raw), &e) != nil || len(e.ID) != 36 {
		return
	}
	g.mu.Lock()
	if e.Kind == "stop" && e.ID == g.pending {
		g.pending = ""
	}
	if e.Kind == "allow" && !g.stopped && g.pending == "" && g.active == "" {
		g.pending = e.ID
		g.mu.Unlock()
		ok := g.driver.confirm()
		g.mu.Lock()
		if g.pending != e.ID || g.stopped {
			g.mu.Unlock()
			return
		}
		g.pending = ""
		if ok && g.driver.safe() {
			g.active = e.ID
			g.next = 1
			g.queue = make(map[int]Event)
			g.reply = reply
			g.deadline = time.Now().Add(4 * time.Second)
			go g.watch(e.ID)
		}
		enabled := g.active == e.ID
		g.mu.Unlock()
		respond(reply, e.ID, enabled)
		return
	}
	if g.active != e.ID {
		g.mu.Unlock()
		return
	}
	if e.Kind == "stop" || !g.driver.safe() || time.Now().After(g.deadline) || !g.ordered(e) {
		g.close()
		g.mu.Unlock()
		respond(reply, e.ID, false)
		return
	}
	g.mu.Unlock()
}

// Wails は受信ごとに goroutine を起動するため、到着順に実行すると解放が押下に先行し得る。
func (g *Gate) ordered(e Event) bool {
	if e.Seq < g.next || e.Seq-g.next >= 32 {
		return false
	}
	g.queue[e.Seq] = e
	for {
		item, ok := g.queue[g.next]
		if !ok {
			return true
		}
		delete(g.queue, g.next)
		g.next++
		if !g.process(item) {
			return false
		}
	}
}
func (g *Gate) process(e Event) bool {
	switch e.Kind {
	case "alive":
		g.deadline = time.Now().Add(4 * time.Second)
		return true
	case "reset":
		g.driver.release()
		return true
	case "move", "button", "wheel", "key":
		return g.driver.apply(e)
	}
	return false
}
func (g *Gate) watch(id string) {
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		g.mu.Lock()
		if g.active != id {
			g.mu.Unlock()
			return
		}
		if !g.driver.safe() || time.Now().After(g.deadline) {
			reply := g.reply
			g.close()
			g.mu.Unlock()
			respond(reply, id, false)
			return
		}
		g.mu.Unlock()
	}
}
func (g *Gate) close() {
	g.driver.release()
	g.active = ""
	g.queue = nil
	g.reply = nil
}
func (g *Gate) Stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopped = true
	g.pending = ""
	g.close()
}
