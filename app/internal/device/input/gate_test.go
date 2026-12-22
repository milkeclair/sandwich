package input

import (
	"testing"
	"time"
)

type recorder struct {
	events   []Event
	releases int
}

func (*recorder) foreground() uint32 { return 1 }

func (*recorder) safe() bool { return true }

func (r *recorder) apply(e Event) bool { r.events = append(r.events, e); return true }

func (r *recorder) release() { r.releases++ }

const (
	sample = "12345678-1234-1234-1234-123456789012"
	press  = `{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":1,"monitor":1,"code":"KeyA","down":true}`
)

func ignore(string) {}

func TestBeforeApproval(t *testing.T) {
	r := &recorder{}
	g := Gate{driver: r}

	g.Receive(press, ignore)

	if len(r.events) != 0 {
		t.Fatal("承認前に入力が実行された")
	}
}

const allow = `{"id":"12345678-1234-1234-1234-123456789012","kind":"allow","seq":0}`

func TestApproved(t *testing.T) {
	calls := &recorder{}
	g := Gate{driver: calls}
	defer g.Stop()
	g.Receive(allow, ignore)
	g.Receive(press, ignore)

	if len(calls.events) != 1 {
		t.Fatal("許可直後のキーが届かない")
	}
}

type blocked struct{ recorder }

func (*blocked) safe() bool { return false }

func TestBlocked(t *testing.T) {
	r := &blocked{}
	g := Gate{driver: r}
	defer g.Stop()
	g.Receive(allow, ignore)

	if g.active != "" {
		t.Fatal("操作できない画面で受信を開始した")
	}
}

func active(r device) *Gate {
	return &Gate{driver: r, active: sample, deadline: time.Now().Add(time.Minute), next: 1, queue: make(map[int]Event)}
}

func TestOrdering(t *testing.T) {
	r := &recorder{}
	g := active(r)
	g.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":2,"monitor":1,"code":"KeyA","down":false}`, ignore)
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

type focused struct {
	recorder
	monitor uint32
}

func (r *focused) foreground() uint32 { return r.monitor }

func TestPreviousMonitor(t *testing.T) {
	r := &focused{monitor: 3}
	g := active(r)
	g.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":1,"monitor":4,"code":"Digit4","down":true}`, ignore)

	if len(r.events) != 0 {
		t.Fatal("切替前のモニターにキーが届いた")
	}
}

func TestCurrentMonitor(t *testing.T) {
	r := &focused{monitor: 4}
	g := active(r)
	g.Receive(`{"id":"12345678-1234-1234-1234-123456789012","kind":"key","seq":1,"monitor":4,"code":"Digit4","down":true}`, ignore)

	if len(r.events) != 1 {
		t.Fatal("選択中のモニターにキーが届かない")
	}
}

func TestUnknownFocus(t *testing.T) {
	r := &focused{}
	g := active(r)
	g.Receive(press, ignore)

	if len(r.events) != 0 {
		t.Fatal("入力先不明のキーが届いた")
	}
}

func TestFocusDenied(t *testing.T) {
	calls := &recorder{}
	g := Gate{driver: calls}
	g.process(Event{Kind: "focus", Monitor: 2})
	g.process(Event{Kind: "key", Monitor: 2, Code: "KeyA", Down: true})

	if len(calls.events) != 1 || calls.events[0].Kind != "focus" {
		t.Fatal(calls.events)
	}
}

func TestKeepFocus(t *testing.T) {
	r := &recorder{}
	g := Gate{driver: r}
	g.process(Event{Kind: "focus", Monitor: 1})

	if len(r.events) != 0 {
		t.Fatal("入力先が同じ画面なら他のウィンドウを前に出さない")
	}
}

func TestTimeout(t *testing.T) {
	g := active(&recorder{})
	g.deadline = time.Now().Add(-time.Second)
	g.Receive(press, ignore)

	if !g.TimedOut() {
		t.Fatal("通信断を検出できなかった")
	}
}

func TestLockedTimeout(t *testing.T) {
	g := active(&blocked{})
	g.deadline = time.Now().Add(-time.Second)
	g.Receive(press, ignore)

	if g.TimedOut() {
		t.Fatal("ロック中に再接続を要求した")
	}
}

type restricted struct{ blocked }

func (*restricted) blockReason() string { return "画面収録" }

func TestBlockReason(t *testing.T) {
	gate := Gate{driver: &restricted{}}
	defer gate.Stop()
	gate.Receive(allow, ignore)

	if got := gate.BlockReason(); got != "画面収録" {
		t.Fatalf("共有を開始できない理由 = %q", got)
	}
}

func TestCancelledStart(t *testing.T) {
	gate := Gate{driver: &restricted{}}
	gate.Stop()
	gate.Receive(allow, ignore)

	if got := gate.BlockReason(); got != "" {
		t.Fatalf("開始前に終了したのに権限エラー = %q", got)
	}
}
