package viewer

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func TestInboundStats(t *testing.T) {
	frame := []byte{0x82, 0x49, 0x83, 0x42, 0, 0x27, 0xf0, 0x16, 0x70, 0}
	conn := exchange(t, webrtc.MimeTypeVP9, frame, frame)
	deadline := time.Now().Add(3 * time.Second)

	for {
		stats := reports(conn)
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
