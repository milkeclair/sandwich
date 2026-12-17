package input

import (
	"testing"
	"time"
)

type recorder struct {
	events   []Event
	releases int
}

func (*recorder) confirm() bool        { return false }
func (*recorder) safe() bool           { return true }
func (r *recorder) apply(e Event) bool { r.events = append(r.events, e); return true }
func (r *recorder) release()           { r.releases++ }

const sample = "12345678-1234-1234-1234-123456789012"
const press = `{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":1,"code":"KeyA","down":true}`

func ignore(string) {}
func TestDenied(t *testing.T) {
	r := &recorder{}
	g := Gate{driver: r}
	g.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"allow"}`, ignore)
	g.Receive(press, ignore)
	if len(r.events) != 0 {
		t.Fatal("拒否後に入力が実行された")
	}
}
func active(r device) *Gate {
	return &Gate{driver: r, active: sample, deadline: time.Now().Add(time.Minute), next: 1, queue: make(map[int]Event)}
}
func TestOrdering(t *testing.T) {
	r := &recorder{}
	g := active(r)
	g.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"code":"KeyA","down":false}`, ignore)
	g.Receive(press, ignore)
	if len(r.events) != 2 || !r.events[0].Down || r.events[1].Down {
		t.Fatal("押下と解放の順序が異なる")
	}
}
func TestStop(t *testing.T) {
	r := &recorder{}
	g := active(r)
	g.Receive(press, ignore)
	g.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"stop"}`, ignore)
	if r.releases != 1 {
		t.Fatal("停止時の解放回数が異なる")
	}
}
func TestExpired(t *testing.T) {
	r := &recorder{}
	g := active(r)
	g.deadline = time.Now().Add(-time.Second)
	g.Receive(press, ignore)
	if len(r.events) != 0 {
		t.Fatal("期限切れ後に入力された")
	}
}
