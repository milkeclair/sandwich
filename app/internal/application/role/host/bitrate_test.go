package host

import (
	"image"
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

func TestLinkRecovery(t *testing.T) {
	now := time.Now()
	var b bitrate
	b.update(now, 500000)
	b.update(now.Add(250*time.Millisecond), targetBPS)

	if b.bps != 550000 {
		t.Fatal("帯域の回復を反映していません", b.bps)
	}
}

func TestNarrowLink(t *testing.T) {
	now := time.Now()
	var b bitrate
	b.update(now, 500000)
	b.update(now.Add(250*time.Millisecond), 600000)

	if b.bps != 500000 {
		t.Fatal("余裕がない回線で早期に増加", b.bps)
	}
}

func TestIdleRate(t *testing.T) {
	now := time.Now()
	load := pressure{start: now, frames: 3, idle: 27, slow: 2}

	setting := quality{fps: 30, size: resolution{original: 1080, pixels: image.Pt(1920, 1080)}}
	if load.suggest(now.Add(time.Second), setting) != 0 {
		t.Fatal("静止画で解像度を下げた")
	}
}
