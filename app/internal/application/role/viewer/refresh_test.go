package viewer

import (
	"bytes"
	"testing"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
)

func TestRefreshInFlight(t *testing.T) {
	builder := newBuilder(0)
	sender := rtp.NewPacketizer(1200, 96, 1, &codecs.VP9Payloader{}, rtp.NewFixedSequencer(1), videoClock)
	delta := []byte{0x86, 1}
	builder.Push(sender.Packetize(delta, 3000)[0])
	builder.Flush()
	builder.Pop()

	key := append([]byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}, bytes.Repeat([]byte{1}, 700000)...)

	for _, part := range sender.Packetize(key, 3000) {
		builder.Push(part)
		builder.Pop()

		if builder.needsRefresh(part) {
			t.Fatal("復旧用の画像を受信中に次の画像を要求しました")
		}
	}
}

func TestRefreshAfterLoss(t *testing.T) {
	builder := newBuilder(0)
	builder.lost = true

	next := packet(packetTime{seq: 5, stamp: 9000}, 0x4c, 0x86)
	if !builder.needsRefresh(next) {
		t.Fatal("差分画像が続いても復旧を再要求できません")
	}
}

func TestRefreshInterval(t *testing.T) {
	track := new(videoTrack)
	now := time.Now()
	track.reserveRefresh(now)

	if track.reserveRefresh(now.Add(refreshInterval - time.Nanosecond)) {
		t.Fatal("直前に送信した復旧要求を繰り返しました")
	}
}

func TestRefreshAgain(t *testing.T) {
	track := new(videoTrack)
	now := time.Now()
	track.reserveRefresh(now)

	if !track.reserveRefresh(now.Add(refreshInterval)) {
		t.Fatal("再要求できる時刻になっても復旧が止まっています")
	}
}

func TestIndependentRefresh(t *testing.T) {
	first, second := new(videoTrack), new(videoTrack)
	now := time.Now()
	first.reserveRefresh(now)

	if !second.reserveRefresh(now) {
		t.Fatal("前の画面の復旧要求で切り替え先まで待たされました")
	}
}
