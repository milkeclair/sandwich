package host

import (
	"testing"
	"time"
)

func TestBurst(t *testing.T) {
	var b budget

	now := time.Now()
	if b.reserve(now, packetCost{size: burstBytes, bps: targetBPS}) != 0 {
		t.Fatal("開始時に送出待ち")
	}

	if pause := b.reserve(now, packetCost{size: mtu, bps: targetBPS}); pause != 960*time.Microsecond {
		t.Fatal(pause)
	}
}

func TestIdleBudget(t *testing.T) {
	var b budget
	now := time.Now()
	b.reserve(now, packetCost{size: burstBytes, bps: targetBPS})
	later := now.Add(time.Hour)
	b.reserve(later, packetCost{size: burstBytes, bps: targetBPS})

	if b.reserve(later, packetCost{size: mtu, bps: targetBPS}) == 0 {
		t.Fatal("静止中の送信枠を使い過ぎた")
	}
}

func TestPartialBudget(t *testing.T) {
	var b budget
	now := time.Now()
	b.reserve(now, packetCost{size: burstBytes, bps: targetBPS})
	b.reserve(now.Add(500*time.Microsecond), packetCost{size: mtu, bps: targetBPS})

	if pause := b.reserve(now.Add(960*time.Microsecond), packetCost{size: mtu, bps: targetBPS}); pause != 0 {
		t.Fatal(pause)
	}
}

func TestLowerBitrate(t *testing.T) {
	var b budget
	now := time.Now()
	b.reserve(now, packetCost{size: burstBytes, bps: targetBPS})

	if pause := b.reserve(now, packetCost{size: mtu, bps: 500000}); pause != 7680*time.Microsecond {
		t.Fatal(pause)
	}
}

func TestBusyDisplay(t *testing.T) {
	// 高帯域時にタイマーが1ms単位で発火する場合を再現する。
	const rate = 50_000_000
	const fps = 60
	const packets = rate / 8 / fps / mtu
	var b budget
	start := time.Now()
	now := start

	for range packets {
		packet := packetCost{size: mtu, bps: rate}
		if b.reserve(now, packet) > 0 {
			now = now.Add(time.Millisecond)
			if b.reserve(now, packet) > 0 {
				t.Fatal("タイマー満了後も送信できません")
			}
		}
	}

	elapsed := now.Sub(start)
	t.Logf("%d packets in %s", packets, elapsed)

	if elapsed > time.Second/fps {
		t.Fatal("次のフレームに間に合いません", elapsed)
	}
}

func TestFastBurst(t *testing.T) {
	const rate = 50_000_000
	const ceiling = 8
	var b budget

	now := time.Now()
	for range ceiling {
		if b.reserve(now, packetCost{size: mtu, bps: rate}) > 0 {
			return
		}
	}

	if b.reserve(now, packetCost{size: mtu, bps: rate}) == 0 {
		t.Fatal("高帯域でも一度に送りすぎない")
	}
}
