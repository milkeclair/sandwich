package wailsapi

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDesktopHandoff(t *testing.T) {
	t.Setenv("SANDWICH_RESTART", "")

	devices := NewHostDevices("https://example.org/", filepath.Join(t.TempDir(), "receiving-stopped"))
	if devices.ownership.handoff != (runtime.GOOS == "windows" || runtime.GOOS == "linux") {
		t.Fatal("通常起動時の受付引き継ぎ設定が異なります")
	}
}

func TestHandoffPaused(t *testing.T) {
	fixture := competingReceiver(t)
	first, next := fixture.first, fixture.next

	next.ownership.marker = filepath.Join(next.profile.tickets.Dir, "receiving-stopped")
	if err := os.WriteFile(next.ownership.marker, nil, privateFile); err != nil {
		t.Fatal(err)
	}

	first.Close()

	if receiver, err := next.Receiver(t.Context()); err != nil || receiver != nil {
		t.Fatal("停止を保存した後に受信を引き継ぎました", err)
	}
}

func TestHandoffResume(t *testing.T) {
	fixture := competingReceiver(t)
	first, next, previous := fixture.first, fixture.next, fixture.receiver
	next.ownership.marker = filepath.Join(next.profile.tickets.Dir, "receiving-stopped")
	first.Close()

	receiver, err := next.Receiver(t.Context())
	if err != nil || receiver == nil || receiver.Device != previous.Device {
		t.Fatal("同じ端末で受付を再開できません", err)
	}
}
