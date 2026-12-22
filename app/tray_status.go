package main

import "sync"

type trayStatus struct {
	mu      sync.Mutex
	local   string
	mode    string
	display func(string)
}

func (t *trayStatus) current() (string, string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.local, t.mode
}

func (t *trayStatus) share(local string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.local = local
	if local == "" {
		t.mode = "idle"
	} else {
		t.mode = "sharing"
	}
	t.display(t.mode)
}

func (t *trayStatus) show(mode string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	// 画面が起動した時点で、共有開始と終了の両方が通知待ちの場合がある。
	if t.local == "" && mode != "sharing" {
		t.mode = mode
		t.display(mode)
	}
}
