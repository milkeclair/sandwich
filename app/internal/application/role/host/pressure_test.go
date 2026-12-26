package host

import (
	"testing"
	"testing/synctest"
	"time"
)

type testOutput struct{ output }

func pacedOutput() *testOutput {
	f := &testOutput{}
	f.video = &video{}
	f.video.tracks = []*videoTrack{newTrack(sink{})}
	f.video.codec = "vp9"
	f.sender.bps = targetBPS
	f.sender.load.start = time.Now()
	f.last, f.sent = []byte{1}, time.Now()

	return f
}

func (f *testOutput) send(t *testing.T, size int) {
	t.Helper()
	key := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}

	frame := picture{encoded: append(key, make([]byte, size)...), captured: time.Now()}
	if reason := f.publish(t.Context(), frameTarget{}, frame); reason != "" {
		t.Fatal(reason)
	}
}

func drainPicture(t *testing.T, sender *pacer) {
	t.Helper()

	for sender.wait != nil {
		<-sender.wait

		if err := sender.flush(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPacedRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := pacedOutput()
		defer f.sender.stop()
		f.sender.load.fast = 9
		start := time.Now()

		for n := range 60 {
			f.send(t, 18000)
			drainPicture(t, &f.sender)
			time.Sleep(time.Until(start.Add(time.Duration(n+1) * time.Second / 60)))
		}

		if f.sender.load.frames != 60 {
			t.Fatal("送信完了したフレーム数が一致しません", f.sender.load.frames)
		}

		setting := quality{fps: 60, size: resolution{limit: 720, original: 1080}}
		if got := f.sender.load.suggest(time.Now(), setting); got != 720 {
			t.Fatal("送出の待ち時間を無視して解像度を上げました", got)
		}
	})
}

func TestRateDuringSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := pacedOutput()
		defer f.sender.stop()
		f.send(t, 8*mtu)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		f.configure(command{Kind: "rate", FPS: 60}, playback{ticker: ticker})
		drainPicture(t, &f.sender)

		if f.sender.load.frames != 0 {
			t.Fatal("変更前の映像を新しいFPSで集計しました")
		}
	})
}

func TestPacedBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := pacedOutput()
		defer f.sender.stop()
		start := time.Now()

		for n := range 30 {
			f.send(t, 16000)
			drainPicture(t, &f.sender)
			time.Sleep(time.Until(start.Add(time.Duration(n+1) * time.Second / 30)))
		}

		if f.sender.load.busy <= 0 || f.sender.load.busy >= time.Second/2 {
			t.Fatal("送出後の次のフレームまでの待機は負荷に含めません", f.sender.load.busy)
		}
	})
}
