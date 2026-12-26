package host

import (
	"testing"
	"time"
)

func TestRateDrop(t *testing.T) {
	var rate bitrate
	now := time.Now()
	rate.update(now, targetBPS)
	rate.update(now.Add(time.Millisecond), 500000)

	if rate.bps != 500000 {
		t.Fatal(rate.bps)
	}
}

func TestRateRise(t *testing.T) {
	var rate bitrate
	now := time.Now()
	rate.update(now, 1000000)
	rate.update(now.Add(time.Second), targetBPS)
	rate.update(now.Add(1100*time.Millisecond), targetBPS)

	if rate.bps != 1100000 {
		t.Fatal(rate.bps)
	}
}

func TestHighCapacity(t *testing.T) {
	now := time.Now()
	rate := bitrate{bps: targetBPS, changed: now}
	rate.update(now.Add(time.Second), 50_000_000)

	if rate.bps != 5_000_000 {
		t.Fatal("高速時の増加幅が違う", rate.bps)
	}
}

func TestEstimateLimit(t *testing.T) {
	now := time.Now()
	rate := bitrate{bps: targetBPS, changed: now}
	rate.update(now.Add(time.Second), 4_100_000)

	if rate.bps != 4_100_000 {
		t.Fatal("推定帯域を超えた", rate.bps)
	}
}

func TestRouteReset(t *testing.T) {
	now := time.Now()
	rate := bitrate{bps: 40_000_000, changed: now}
	rate.route.Revision = 1
	rate.update(now.Add(time.Second), 50_000_000)

	if rate.bps != targetBPS {
		t.Fatal("切り替え前の高い送信量を引き継いだ", rate.bps)
	}
}
