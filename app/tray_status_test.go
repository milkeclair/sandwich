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
