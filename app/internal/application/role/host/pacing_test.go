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
