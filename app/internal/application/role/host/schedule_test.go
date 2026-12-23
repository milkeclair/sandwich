package host

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestReadyFrame(t *testing.T) {
	var frames output
	if !frames.tick() {
		t.Fatal("送信可能な画面の取得を保留")
	}
}

func TestPendingFrame(t *testing.T) {
	var frames output

	frames.sender.wait = make(chan time.Time)
	if frames.tick() {
		t.Fatal("送出中に画面を取得")
	}

	frames.sender.wait = nil
	if !frames.resume() {
		t.Fatal("送出後も次の周期まで待っている")
	}
}

func TestPartialFrame(t *testing.T) {
	var frames output
	frames.sender.wait = make(chan time.Time)
	frames.tick()

	if frames.resume() {
		t.Fatal("送出の途中で次の画面を取得")
	}
}

func TestCoalescedTicks(t *testing.T) {
	frames := output{metrics: new(measurements)}
	frames.sender.wait = make(chan time.Time)
	frames.tick()
	frames.tick()
	frames.tick()

	frames.sender.wait = nil
	if !frames.resume() || frames.resume() || frames.metrics.coalesced != 2 {
		t.Fatal("最新の取得要求だけを残せていない")
	}
}

func TestNoTick(t *testing.T) {
	var frames output
	if frames.resume() {
		t.Fatal("目標FPSより早く次の画面を取得")
	}
}

func TestInputDuringSend(t *testing.T) {
	frames := output{}
	frames.sender.wait = make(chan time.Time)
	incoming := make(chan command, 2)
	incoming <- command{Kind: "move"}
	incoming <- command{Kind: "key"}

	reason := frames.awaitFrame(t.Context(), frameLoop{deadline: nil, ticks: nil, incoming: incoming, handle: func(cmd command) string {
		if cmd == (command{Kind: "key"}) {
			return end
		}

		return ""
	}})
	if reason != end {
		t.Fatal("入力で送出途中の画面取得を開始")
	}
}

func TestResumeAfterFlush(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var frames output
		tick := time.After(time.Millisecond)
		frames.sender.wait = time.After(2 * time.Millisecond)

		deadline := time.After(3 * time.Millisecond)
		if reason := frames.awaitFrame(t.Context(), frameLoop{deadline: deadline, ticks: tick, incoming: nil, handle: nil}); reason != "" {
			t.Fatal("送出が終わっても取得を再開できなかった", reason)
		}

		if frames.sender.wait != nil {
			t.Fatal("送出完了を待たずに取得を再開した")
		}
	})
}
