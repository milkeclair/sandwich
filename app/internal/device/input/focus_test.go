package input

import "testing"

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
	g.process(Event{Kind: "focus", Monitor: 2}, nil)
	g.process(Event{Kind: "key", Monitor: 2, Code: "KeyA", Down: true}, nil)

	if len(calls.events) != 1 || calls.events[0].Kind != "focus" {
		t.Fatal(calls.events)
	}
}

func TestKeepFocus(t *testing.T) {
	r := &recorder{}
	g := Gate{driver: r}
	g.process(Event{Kind: "focus", Monitor: 1}, nil)

	if len(r.events) != 0 {
		t.Fatal("入力先が同じ画面なら他のウィンドウを前に出さない")
	}
}
