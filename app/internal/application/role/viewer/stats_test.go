package viewer

import (
	"encoding/json"
	"testing"
	"time"
)

func TestReceivedFrames(t *testing.T) {
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	call := exchange(t, frame)

	for _, entry := range call.reports() {
		report, ok := entry.(map[string]any)
		if ok && report["trackIdentifier"] == "screen-1" {
			if report["framesReceived"] != uint64(1) {
				t.Fatalf("組み立て済みの映像は1枚、記録値は%v", report["framesReceived"])
			}

			return
		}
	}

	t.Fatal("モニター1の統計がありません")
}

func TestInboundStats(t *testing.T) {
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	// 1フレームが2パケットに分かれるサイズにする。
	const padding = 1500
	frame = append(frame, make([]byte, padding)...)
	call := exchange(t, frame)
	deadline := time.Now().Add(3 * time.Second)

	for {
		stats := call.reports()
		for _, entry := range stats {
			report, ok := entry.(map[string]any)
			if ok && report["trackIdentifier"] == "screen-1" && report["packetsReceived"] == uint32(2) {
				return
			}
		}

		if time.Now().After(deadline) {
			t.Fatalf("映像の受信数が一致しない: %v", stats)
		}

		time.Sleep(20 * time.Millisecond)
	}
}

func TestStatsRequest(t *testing.T) {
	const id = "60e03ae6-c819-43e3-8832-60ff1096bf58"
	replies := make(chan string, 1)
	session := Session{active: &stream{id: id, peer: loop(t), reply: func(raw string) { replies <- raw }}}
	session.Handle(`{"kind":"stats","id":"`+id+`","request":7}`, nil)

	select {
	case raw := <-replies:
		var result struct{ Request int }
		if err := json.Unmarshal([]byte(raw), &result); err != nil {
			t.Fatal(err)
		}

		if result.Request != 7 {
			t.Fatalf("返された計測番号 = %d", result.Request)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("統計応答なし")
	}
}

func TestOtherSource(t *testing.T) {
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	call := exchange(t, frame)
	current := call.frames[1].Load()
	call.frames[1].Store(&frameCounts{ssrc: current.ssrc + 1})

	for _, entry := range call.reports() {
		report, ok := entry.(map[string]any)
		if ok && report["trackIdentifier"] == "screen-1" {
			if _, exists := report["framesReceived"]; exists {
				t.Fatal("同じ画面の別ストリームの枚数が混入しました")
			}

			return
		}
	}

	t.Fatal("モニター1の統計がありません")
}
