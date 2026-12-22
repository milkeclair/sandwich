package main

import "testing"

func TestTrayBeforeWindow(t *testing.T) {
	var mode string
	tray := trayStatus{display: func(value string) { mode = value }}
	tray.share("first")
	tray.show("listening")

	if mode != "sharing" {
		t.Fatal("遅れた受付通知で共有中の表示が消えた")
	}
}

func TestTrayAfterSharing(t *testing.T) {
	var mode string
	tray := trayStatus{display: func(value string) { mode = value }}
	tray.share("first")
	tray.share("")
	tray.show("sharing")

	if mode != "idle" {
		t.Fatal("終了した共有が再表示された")
	}
}

func TestTrayResume(t *testing.T) {
	var mode string
	tray := trayStatus{display: func(value string) { mode = value }}
	tray.share("first")
	tray.share("")
	tray.show("listening")

	if mode != "listening" {
		t.Fatal("受付再開が表示されない")
	}
}

func TestTrayKeepsDisconnect(t *testing.T) {
	tray := trayStatus{display: func(string) {}}
	tray.share("previous")
	tray.startup("listening")

	if local, mode := tray.current(); local != "previous" || mode != "sharing" {
		t.Fatal("終了前の共有を切断できない")
	}
}

func TestTrayStopDuringCleanup(t *testing.T) {
	tray := trayStatus{display: func(string) {}}
	tray.share("previous")
	tray.startup("listening")
	tray.startup("idle")
	tray.share("")

	if _, mode := tray.current(); mode != "idle" {
		t.Fatal("停止した受付が共有終了後に表示された")
	}
}

func TestTrayAttach(t *testing.T) {
	var tray trayStatus
	tray.startup("starting")
	tray.startup("listening")
	var calls []string
	tray.attach(func(mode string) { calls = append(calls, mode) })

	if len(calls) != 1 || calls[0] != "listening" {
		t.Fatal("受付中だけを表示する必要がある", calls)
	}
}

func TestTrayAttachSharing(t *testing.T) {
	var tray trayStatus
	tray.share("current")
	tray.startup("listening")
	var shown string
	tray.attach(func(mode string) { shown = mode })

	if shown != "sharing" {
		t.Fatal("共有中の切断操作が使えない", shown)
	}
}
