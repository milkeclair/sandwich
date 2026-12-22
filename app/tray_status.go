package main

import "sync"

type trayStatus struct {
	mu      sync.Mutex
	local   string
	mode    string
	next    string
	display func(string)
}

func (t *trayStatus) attach(display func(string)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.display = display
	t.render()
}

func (t *trayStatus) render() {
	if t.display != nil && t.mode != "" {
		t.display(t.mode)
	}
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
		t.mode = t.next
		if t.mode == "" {
			t.mode = trayIdle
		}
	} else {
		t.mode = traySharing
	}

	t.next = ""
	t.render()
}

// 失効した操作端末の共有が終了するまで、新しい受付よりも切断操作を優先する。
func (t *trayStatus) startup(mode string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.local != "" {
		t.next = mode

		return
	}

	t.mode = mode
	t.render()
}

func (t *trayStatus) show(mode string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	// 画面が起動した時点で、共有開始と終了の両方が通知待ちの場合がある。
	if t.local == "" && mode != traySharing {
		t.mode = mode
		t.render()
	}
}
