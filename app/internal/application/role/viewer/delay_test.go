package viewer

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestBufferStats(t *testing.T) {
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	call := exchange(t, frame)

	for _, entry := range call.reports() {
		report, ok := entry.(map[string]any)
		if ok && report["trackIdentifier"] == "screen-1" {
			if report["jitterBufferEmittedCount"] != uint64(1) {
				t.Fatal("取り出したフレーム数を取得できません")
			}

			return
		}
	}

	t.Fatal("映像の統計がありません")
}

func TestBufferDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		builder := newBuilder(0)
		head := packet(packetTime{seq: 1, stamp: 0}, 0x08, 0x82, 0x49, 0x83, 0x42)
		head.Marker = false
		builder.Push(head)
		time.Sleep(25 * time.Millisecond)
		builder.Push(packet(packetTime{seq: 2, stamp: 0}, 0x04, 0, 0x27, 0xf0, 0x16, 0x70, 0))
		builder.Pop()
		stats := map[string]any{}
		builder.counts.report(stats)

		if stats["jitterBufferDelay"] != (25 * time.Millisecond).Seconds() {
			t.Fatal("最初のパケットからの待機時間が一致しません", stats)
		}
	})
}

func TestDropDelay(t *testing.T) {
	builder := newBuilder(0)
	builder.Push(packet(packetTime{seq: 1, stamp: 0}, 0x4c, 0x86))
	builder.Flush()
	builder.Pop()
	stats := map[string]any{}
	builder.counts.report(stats)

	if stats["jitterBufferEmittedCount"] != uint64(0) {
		t.Fatal("復号できずに破棄したフレームが含まれています", stats)
	}
}

func TestStaleArrival(t *testing.T) {
	var starts arrivals
	for stamp := range uint32(historySize + 1) {
		starts.observe(stamp)
	}

	if !starts.take(0).IsZero() {
		t.Fatal("取り出されないフレームの時刻が残りました")
	}
}
