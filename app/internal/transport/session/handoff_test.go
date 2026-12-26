package session

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestLateDesktop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		device := pairing.Device{Binding: strings.Repeat("a", 64)}
		var recovery Recovery
		recovery.Handoff(device, "local")
		started := time.Now()
		failure := Failure{Peer: device, Local: "local", Reason: "lost"}

		first := recovery.Next(failure)
		time.Sleep(time.Duration(first.Seconds) * time.Second)
		failure.Reason = "unavailable"
		second := recovery.Next(failure)
		time.Sleep(time.Duration(second.Seconds) * time.Second)
		last := recovery.Next(failure)
		time.Sleep(time.Duration(last.Seconds) * time.Second)

		if elapsed := time.Since(started); elapsed != time.Minute {
			t.Fatal("ログイン準備の期限に最後の試行が届きません", elapsed)
		}
	})
}

func TestDesktopWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		device := pairing.Device{Binding: strings.Repeat("a", 64)}
		var recovery Recovery
		recovery.Handoff(device, "local")
		recovery.Next(Failure{Peer: device, Local: "local", Reason: "lost"})
		time.Sleep(1500 * time.Millisecond)

		next := recovery.Next(Failure{Peer: device, Local: "local", Reason: "unavailable"})
		if next == nil || next.Seconds != 6 {
			t.Fatal("通信時間を含めて7秒目まで待てません", next)
		}
	})
}

func TestDesktopElapsed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		device := pairing.Device{Binding: strings.Repeat("a", 64)}
		var recovery Recovery
		recovery.Handoff(device, "local")
		recovery.Next(Failure{Peer: device, Local: "local", Reason: "lost"})
		failure := Failure{Peer: device, Local: "local", Reason: "unavailable"}
		recovery.Next(failure)
		time.Sleep(22 * time.Second)

		next := recovery.Next(failure)
		if next == nil || next.Seconds != 38 {
			t.Fatal("最初の引き継ぎからの経過時間を反映できません", next)
		}
	})
}

func TestOrdinaryRetry(t *testing.T) {
	device := pairing.Device{Binding: strings.Repeat("a", 64)}
	var recovery Recovery
	recovery.Reset(device, "local")
	failure := Failure{Peer: device, Local: "local", Reason: "unavailable"}
	recovery.Next(failure)
	recovery.Next(failure)

	if next := recovery.Next(failure); next == nil || next.Seconds != 4 {
		t.Fatal("通常の接続にログイン待ちが適用されました", next)
	}
}
