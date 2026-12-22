package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOnline(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	client := New(srv.URL + "/")
	t.Cleanup(client.Close)
	client.transport = srv.Client().Transport
	client.credential = ticket
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	events := make(chan event, 16)
	client.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"connect","Path":"/v2/host/ABCD-EFGH-JKMN"}`, Window{Reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Error("不正なイベント")
		}

		events <- msg
	}})

	for _, delay := range []string{"1", "2", "4", "8", "16", "30", "60"} {
		select {
		case msg := <-events:
			if msg.Kind != "retry" || msg.Data != delay {
				t.Fatalf("待ち時間 %s 秒を期待: %v", delay, msg)
			}
		case <-ctx.Done():
			t.Fatalf("回線復帰後に %s 秒の再試行に進まなかった", delay)
		}

		if delay != "60" {
			client.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"online"}`, Window{})
		}
	}

	client.Handle(`{"ID":"12345678-1234-1234-1234-123456789012","Action":"close"}`, Window{})

	if msg := next(t, events); msg.Kind != "close" {
		t.Fatalf("受信停止後に再試行した: %v", msg)
	}
}
