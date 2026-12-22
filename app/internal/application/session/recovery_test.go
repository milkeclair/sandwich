package session

import (
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestHandoffLimit(t *testing.T) {
	device := pairing.Device{Binding: strings.Repeat("a", 64)}
	var retry Recovery
	retry.Handoff(device, "local")
	if p := retry.Next(device, "local", "lost"); p == nil || !p.DesktopOnly || p.Seconds != 1 {
		t.Fatal(p)
	}
	if p := retry.Next(device, "local", "busy"); p == nil || !p.DesktopOnly || p.Seconds != 2 {
		t.Fatal(p)
	}
	if p := retry.Next(device, "local", "unavailable"); p == nil || !p.DesktopOnly || p.Seconds != 4 {
		t.Fatal(p)
	}
	if retry.Next(device, "local", "failed") != nil {
		t.Fatal("4回目を予約しました")
	}
}

func TestHandoffReset(t *testing.T) {
	device := pairing.Device{Binding: strings.Repeat("a", 64)}
	var retry Recovery
	retry.Handoff(device, "local")
	retry.Reset(device, "new")
	if p := retry.Next(device, "new", "lost"); p == nil || p.DesktopOnly {
		t.Fatal("通常共有の成立後も復旧画面の制限が残っています")
	}
}
