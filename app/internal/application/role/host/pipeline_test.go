package host

import (
	"image"
	"testing"
	"testing/synctest"
	"time"
)

func TestShortTail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := pacedOutput()
		defer f.sender.stop()
		f.send(t, 4*mtu)

		if !f.tick() {
			t.Fatal("短い待機で次の取得を止めた")
		}

		if err := f.sender.drain(t.Context()); err != nil {
			t.Fatal(err)
		}
	})
}

func TestLongTail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := pacedOutput()
		defer f.sender.stop()
		f.send(t, 20*mtu)

		if f.tick() {
			t.Fatal("送出待ちの長い映像を蓄積した")
		}
	})
}

func TestSevereLoad(t *testing.T) {
	now := time.Now()
	p := pressure{start: now, slow: 1, frames: 28}

	q := quality{fps: 60, size: resolution{original: 1080, pixels: image.Pt(1920, 1080)}}
	if p.suggest(now.Add(time.Second), q) != 900 {
		t.Fatal("半分以下のFPSでも解像度を維持した")
	}
}

func TestRestoreOriginal(t *testing.T) {
	now := time.Now()
	p := pressure{start: now, fast: 5, frames: 55, busy: time.Second / 2}

	q := quality{fps: 60, size: resolution{original: 1080, limit: 900, pixels: image.Pt(1600, 900)}}
	if p.suggest(now.Add(time.Second), q) != 0 {
		t.Fatal("余裕が戻っても原寸に復帰しない")
	}
}

func TestPendingTail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := pacedOutput()
		defer f.sender.stop()
		f.send(t, 10*mtu)

		f.pending = true
		for f.sender.wait != nil {
			<-f.sender.wait

			if err := f.sender.flush(t.Context()); err != nil {
				t.Fatal(err)
			}

			if f.resume() {
				if f.sender.wait == nil {
					t.Fatal("次の画像取得が全パケットの送出完了まで遅れた")
				}

				return
			}
		}

		t.Fatal("保留した取得が再開されない")
	})
}

func TestCongestedFrame(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := pacedOutput()
		defer f.sender.stop()
		f.send(t, 10*mtu)
		f.sender.estimate = func() int { return targetBPS / 2 }
		<-f.sender.wait

		if err := f.sender.flush(t.Context()); err != nil {
			t.Fatal(err)
		}

		if f.sender.bps != targetBPS/2 {
			t.Fatal("送出待ちの間に帯域の低下を反映できません")
		}
	})
}

func TestOverlapTime(t *testing.T) {
	now := time.Now()
	var p pressure
	p.recordFrame(now, now.Add(12*time.Millisecond))
	p.recordFrame(now.Add(8*time.Millisecond), now.Add(20*time.Millisecond))

	if p.busy != 20*time.Millisecond {
		t.Fatal(p.busy)
	}
}
