package host

import (
	"testing"
	"time"
)

func TestBurst(t *testing.T) {
	var b budget

	now := time.Now()
	if b.reserve(now, burstBytes, targetBPS) != 0 {
		t.Fatal("開始時に送出待ち")
	}

	if pause := b.reserve(now, mtu, targetBPS); pause != 960*time.Microsecond {
		t.Fatal(pause)
	}
}

func TestIdleBudget(t *testing.T) {
	var b budget
	now := time.Now()
	b.reserve(now, burstBytes, targetBPS)
	later := now.Add(time.Hour)
	b.reserve(later, burstBytes, targetBPS)

	if b.reserve(later, mtu, targetBPS) == 0 {
		t.Fatal("静止中の送信枠を使い過ぎた")
	}
}

func TestPartialBudget(t *testing.T) {
	var b budget
	now := time.Now()
	b.reserve(now, burstBytes, targetBPS)
	b.reserve(now.Add(500*time.Microsecond), mtu, targetBPS)

	if pause := b.reserve(now.Add(960*time.Microsecond), mtu, targetBPS); pause != 0 {
		t.Fatal(pause)
	}
}

func TestLowerBitrate(t *testing.T) {
	var b budget
	now := time.Now()
	b.reserve(now, burstBytes, targetBPS)

	if pause := b.reserve(now, mtu, 500000); pause != 7680*time.Microsecond {
		t.Fatal(pause)
	}
}
