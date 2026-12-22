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
