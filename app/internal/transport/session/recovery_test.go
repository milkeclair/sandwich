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

	if p := retry.Next(Failure{Peer: device, Local: "local", Reason: "lost"}); p == nil || !p.DesktopOnly || p.Seconds != 1 {
		t.Fatal(p)
	}

	if p := retry.Next(Failure{Peer: device, Local: "local", Reason: "busy"}); p == nil || !p.DesktopOnly || p.Seconds != 2 {
		t.Fatal(p)
	}

	if p := retry.Next(Failure{Peer: device, Local: "local", Reason: "unavailable"}); p == nil || !p.DesktopOnly || p.Seconds != 4 {
		t.Fatal(p)
	}

	if retry.Next(Failure{Peer: device, Local: "local", Reason: "failed"}) != nil {
		t.Fatal("4回目を予約しました")
	}
}

func TestHandoffReset(t *testing.T) {
	device := pairing.Device{Binding: strings.Repeat("a", 64)}
	var retry Recovery
	retry.Handoff(device, "local")
	retry.Reset(device, "new")

	if p := retry.Next(Failure{Peer: device, Local: "new", Reason: "lost"}); p == nil || p.DesktopOnly {
		t.Fatal("通常共有の成立後も復旧画面の制限が残っています")
	}
}

func TestHandoffPreparing(t *testing.T) {
	device := pairing.Device{Binding: strings.Repeat("a", 64)}
	var retry Recovery
	retry.Handoff(device, "local")
	retry.Next(Failure{Peer: device, Local: "local", Reason: "lost"})

	plan := retry.Next(Failure{Peer: device, Local: "local", Reason: "screen_unavailable"})
	if plan == nil || !plan.DesktopOnly || plan.Attempt != 2 || plan.Seconds != 2 {
		t.Fatal("通常画面を待つ2回目の予約がありません", plan)
	}
}

func TestHandoffPreparingLimit(t *testing.T) {
	device := pairing.Device{Binding: strings.Repeat("a", 64)}
	var retry Recovery
	retry.Handoff(device, "local")
	retry.Next(Failure{Peer: device, Local: "local", Reason: "lost"})
	retry.Next(Failure{Peer: device, Local: "local", Reason: "busy"})
	retry.Next(Failure{Peer: device, Local: "local", Reason: "screen_unavailable"})

	if retry.Next(Failure{Peer: device, Local: "local", Reason: "screen_unavailable"}) != nil {
		t.Fatal("画面の準備中に上限を超えました")
	}
}

func TestScreenUnavailable(t *testing.T) {
	device := pairing.Device{Binding: strings.Repeat("a", 64)}
	var retry Recovery
	retry.Reset(device, "local")

	if retry.Next(Failure{Peer: device, Local: "local", Reason: "screen_unavailable"}) != nil {
		t.Fatal("通常の接続で画面の準備を待ちました")
	}
}

func TestHandoffRejected(t *testing.T) {
	device := pairing.Device{Binding: strings.Repeat("a", 64)}
	var retry Recovery
	retry.Handoff(device, "local")

	if retry.Next(Failure{Peer: device, Local: "local", Reason: "rejected"}) != nil {
		t.Fatal("相手の拒否後に再試行しました")
	}
}
