package main

import "sync"

type trayStatus struct {
	mu      sync.Mutex
	local   string
	display func(string)
}

func (t *trayStatus) current() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.local
}

func (t *trayStatus) share(local string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.local = local
	if local == "" {
		t.display("idle")
	} else {
		t.display("sharing")
	}
}

func (t *trayStatus) show(mode string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	// 画面が起動した時点で、共有開始と終了の両方が通知待ちの場合がある。
	if t.local == "" && mode != "sharing" {
		t.display(mode)
	}
}
