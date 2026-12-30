package input

import (
	"encoding/json"
	"testing"
)

type monitorRecorder struct {
	administrativeTargetRecorder
	monitor uint32
}

func (driver *monitorRecorder) foreground() uint32 { return driver.monitor }

func TestAdministrativeFocus(t *testing.T) {
	probe := startFocusTest(t)
	probe.send(t, Event{Kind: "reset", Seq: 1})
	probe.send(t, Event{Kind: focusEvent, Seq: 2, Monitor: 2})
	probe.send(t, Event{Kind: buttonEvent, Seq: 3, Monitor: 2, Code: "left", Down: true})

	if probe.channel.closed || probe.channel.Len() != 0 || len(probe.driver.events) != 1 || probe.driver.events[0].Kind != focusEvent {
		t.Fatal("フォーカスを確認する前に操作を送ったか、管理入力を解除した")
	}

	probe.driver.monitor, probe.driver.window = 2, 43
	probe.send(t, Event{Kind: buttonEvent, Seq: 4, Monitor: 1, Code: "left", Down: true})
	probe.send(t, Event{Kind: buttonEvent, Seq: 5, Monitor: 2, Code: "left", Down: true})
	probe.checkClick(t)
}

func TestQueuedFocus(t *testing.T) {
	probe := startFocusTest(t)

	probe.send(t, Event{Kind: focusEvent, Seq: 2, Monitor: 2})
	probe.send(t, Event{Kind: buttonEvent, Seq: 3, Monitor: 2, Code: "left", Down: true})
	probe.send(t, Event{Kind: "reset", Seq: 1})

	if probe.channel.closed || probe.channel.Len() != 0 || len(probe.driver.events) != 1 || probe.driver.events[0].Monitor != 2 {
		t.Fatal("古いクリックを破棄し、順序待ちのフォーカスを処理できなかった")
	}

	probe.driver.monitor, probe.driver.window = 2, 43
	probe.send(t, Event{Kind: buttonEvent, Seq: 4, Monitor: 2, Code: "left", Down: true})
	probe.checkClick(t)
}

func TestFocusSuspended(t *testing.T) {
	probe := startFocusTest(t)
	probe.send(t, Event{Kind: focusEvent, Seq: 1, Monitor: 2})
	probe.send(t, Event{Kind: SuspendEvent, Seq: 2})

	if !probe.channel.closed || probe.channel.Len() != 0 {
		t.Fatal("表示を休止しても管理入力が停止しなかった")
	}
}

type focusProbe struct {
	driver  *monitorRecorder
	gate    *Gate
	channel *recordingAdministrativeChannel
}

func startFocusTest(t *testing.T) focusProbe {
	t.Helper()

	driver := &monitorRecorder{elevated: true, monitor: 1}
	gate := active(driver)
	t.Cleanup(gate.Stop)

	channel := &recordingAdministrativeChannel{}
	if !gate.ArmAdministrative(sample, AdministrativeGrant{Channel: channel, Approved: func() bool { return true }}) {
		t.Fatal("管理操作を開始できなかった")
	}

	channel.Reset()

	return focusProbe{driver: driver, gate: gate, channel: channel}
}

func (probe focusProbe) send(t *testing.T, event Event) {
	t.Helper()

	event.ID = sample

	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}

	probe.gate.Receive(string(raw), ignore)
}

func (probe focusProbe) checkClick(t *testing.T) {
	t.Helper()

	var click managerAction

	decoder := json.NewDecoder(probe.channel)
	if decoder.Decode(&click) != nil || click.Kind != clickAction || click.Target == nil || click.Target.Window != 43 || decoder.More() {
		t.Fatal("フォーカス確認後に新しい対象へクリックが届かなかった", click)
	}
}

type focusPointerRecorder struct{ monitorRecorder }

func (driver *focusPointerRecorder) applyFocusPointer(event Event) bool {
	return driver.apply(event)
}

func TestFocusClick(t *testing.T) {
	driver := &focusPointerRecorder{}
	driver.monitor = 1
	driver.elevated = true
	probe := focusProbe{gate: active(driver), channel: &recordingAdministrativeChannel{}}
	defer probe.gate.Stop()

	approved := func() bool { return true }
	if !probe.gate.ArmAdministrative(sample, AdministrativeGrant{Channel: probe.channel, Approved: approved}) {
		t.Fatal("管理操作を開始できなかった")
	}

	probe.channel.Reset()
	probe.send(t, Event{Kind: focusEvent, Seq: 1, Monitor: 2})
	probe.send(t, Event{Kind: buttonEvent, Seq: 2, Monitor: 1, Code: "left", Down: true})
	probe.send(t, Event{Kind: keyEvent, Seq: 3, Monitor: 2, Code: "KeyA", Down: true})
	probe.send(t, Event{Kind: buttonEvent, Seq: 4, Monitor: 2, Code: "left", Down: true})

	if len(driver.events) != 2 || driver.events[1].Kind != buttonEvent || probe.channel.Len() != 0 {
		t.Fatal("フォーカス待ちのクリックが通常の入力経路へ届かなかった")
	}
}
