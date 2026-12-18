package viewer

import (
	"encoding/json"
	"testing"
	"time"
)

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
