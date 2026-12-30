package input

import (
	"encoding/json"
	"io"
	"math"
	"time"
)

const wheelPixels = "pixel"

// AdministrativeChannel は承認済みの管理操作プロセスと通信する。
type AdministrativeChannel interface {
	io.WriteCloser
	SetDeadline(time.Time) error
}

type administrativeRelay struct {
	channel  AdministrativeChannel
	approved func() bool
	target   func(Event) *managerTarget
	routed   bool
	monitor  uint32
}

type administrativeTargeter interface {
	administrativeTarget(Event) *managerTarget
}

type AdministrativeGrant struct {
	Channel  AdministrativeChannel
	Approved func() bool
}

// ArmAdministrative はローカルで管理操作を許可した共有に補助チャネルを割り当てる。
// approved は同じ許可が有効な間だけ true を返す。失敗時のチャネルの所有者は呼び出し側。
func (g *Gate) ArmAdministrative(session string, grant AdministrativeGrant) bool {
	channel, approved := grant.Channel, grant.Approved
	g.mu.Lock()
	defer g.mu.Unlock()

	if channel == nil || approved == nil || session == "" || g.active != session ||
		g.stopped || time.Now().After(g.deadline) || !g.driver.safe() || !approved() {
		return false
	}

	targeter, ok := g.driver.(administrativeTargeter)
	if !ok {
		return false
	}

	relay := &administrativeRelay{channel: channel, approved: approved, target: targeter.administrativeTarget}

	start := managerAction{Kind: beginAction, Share: session}
	if !start.valid() || !relay.write(start) {
		return false
	}

	g.disarmAdministrative()
	g.driver.release()
	g.route++
	g.admin = relay

	return true
}

func (g *Gate) disarmAdministrative() {
	if g.admin != nil {
		_ = g.admin.channel.Close()
		g.admin = nil
		g.route++
	}
}

func (g *Gate) administrativeTarget(event Event) *managerTarget {
	if event.Relative || g.admin == nil {
		return nil
	}

	switch event.Kind {
	case keyEvent, buttonEvent, moveEvent, wheelEvent:
		return g.admin.target(event)
	}

	return nil
}

// relay が操作を受け取った後は、送出に失敗しても同じ操作を通常入力に戻さない。
func (g *Gate) relay(event Event, target *managerTarget) bool {
	if g.admin == nil {
		return false
	}

	if !g.admin.approved() {
		g.disarmAdministrative()

		return true
	}

	if event.Kind != aliveEvent {
		if target == nil {
			return false
		}

		if !g.admin.routed {
			g.driver.release()
			g.admin.routed = true
		}
	}

	if !g.admin.forward(event, target) {
		g.disarmAdministrative()
	}

	return true
}

func (relay administrativeRelay) forward(event Event, target *managerTarget) bool {
	action, ok := administrativeAction(event, target)
	if !ok {
		return true
	}

	return action.valid() && relay.write(action)
}

func (relay administrativeRelay) write(action managerAction) bool {
	const writeTimeout = 100 * time.Millisecond

	raw, err := json.Marshal(action)
	if err != nil || relay.channel.SetDeadline(time.Now().Add(writeTimeout)) != nil {
		return false
	}

	frame := append(raw, '\n')
	count, err := relay.channel.Write(frame)

	return err == nil && count == len(frame)
}

func administrativeAction(event Event, target *managerTarget) (managerAction, bool) {
	switch event.Kind {
	case aliveEvent:
		return managerAction{Kind: keepaliveAction}, true
	case keyEvent:
		return administrativeKey(keyPress{code: event.Code, down: event.Down}, target)
	case buttonEvent:
		if !event.Down {
			return managerAction{}, false
		}

		event.Kind = clickAction

		return administrativePointer(event, target)
	case moveEvent:
		return administrativePointer(event, target)
	case wheelEvent:
		action := managerAction{Kind: wheelEvent, Scroll: event.Y, Target: target}
		if event.Code != wheelPixels && event.Y != managerWheelStep && event.Y != -managerWheelStep {
			return managerAction{}, false
		}

		return action, action.valid()
	}

	return managerAction{}, false
}

type keyPress struct {
	code string
	down bool
}

func administrativeKey(key keyPress, target *managerTarget) (managerAction, bool) {
	if !key.down {
		return managerAction{}, false
	}

	if character, ok := punctuation(key.code); ok {
		return managerAction{Kind: textAction, Text: string(character), Target: target}, true
	}

	return managerAction{Kind: keyEvent, Code: key.code, Target: target}, managerKey(key.code)
}

func administrativePointer(event Event, target *managerTarget) (managerAction, bool) {
	if event.X < math.MinInt32 || event.X > math.MaxInt32 || event.Y < math.MinInt32 || event.Y > math.MaxInt32 {
		return managerAction{}, false
	}

	x, y := int32(event.X), int32(event.Y)
	action := managerAction{Kind: event.Kind, Point: &managerPoint{X: &x, Y: &y}, Target: target}

	if event.Kind == clickAction {
		action.Code = event.Code
	}

	return action, action.valid()
}
