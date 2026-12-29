package host

import (
	"testing"
	"time"

	"github.com/pion/rtcp"
)

func TestLossReport(t *testing.T) {
	packet := &rtcp.ReceiverReport{Reports: []rtcp.ReceptionReport{{SSRC: 3, FractionLost: 7}}}
	if !congested(packet, 3) {
		t.Fatal("映像の損失が反映されない")
	}
}

func TestOtherStream(t *testing.T) {
	packet := &rtcp.ReceiverReport{Reports: []rtcp.ReceptionReport{{SSRC: 2, FractionLost: 12}, {SSRC: 3, FractionLost: 1}}}
	if congested(packet, 3) {
		t.Fatal("別の映像の損失で制限された")
	}
}

func TestLossBurst(t *testing.T) {
	now := time.Now()
	rate := bitrate{bps: 24_000_000}
	rate.reduce(now)
	rate.reduce(now.Add(500 * time.Millisecond))
	rate.update(now.Add(time.Second), 26_000_000)

	if rate.bps != 18_000_000 {
		t.Fatal(rate.bps)
	}
}

func TestLossRecovery(t *testing.T) {
	now := time.Now()
	rate := bitrate{bps: 24_000_000}
	rate.reduce(now)
	rate.update(now.Add(2*time.Second), 26_000_000)

	if rate.bps != 22_500_000 {
		t.Fatal(rate.bps)
	}
}

func TestLowerEstimate(t *testing.T) {
	now := time.Now()
	rate := bitrate{bps: 24_000_000}
	rate.reduce(now)
	rate.update(now, 8_000_000)

	if rate.bps != 8_000_000 {
		t.Fatal(rate.bps)
	}
}
