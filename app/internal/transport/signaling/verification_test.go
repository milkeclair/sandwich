package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coder/websocket"
)

const verification = `{"ID":"12345678-1234-4234-9234-123456789012","Action":"connect","Path":"/v2/host/ABCD-EFGH-JKMN","Data":"verify"}`

func TestManualVerification(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v2/host/ABCD-EFGH-JKMN" || request.Header.Get("Cookie") != "CF_Authorization="+ticket {
			t.Error("所有者の本人確認付き受付を使用していない")
		}

		socket, err := websocket.Accept(writer, request, nil)
		if err != nil {
			t.Error(err)

			return
		}

		_ = socket.Close(websocket.StatusPolicyViolation, "unregistered")
	}))
	defer server.Close()
	app := WithVault(server.URL+"/", &memory{ticket})
	defer app.Close()
	app.transport = server.Client().Transport
	app.Receiver = func(context.Context) (*Receiver, error) {
		return nil, ErrAccess
	}
	events := make(chan event, 8)
	app.Handle(verification, Window{Reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Error("イベントを読み取れない")
		}

		events <- msg
	}})

	for {
		msg := next(t, events)
		if msg.Kind == "close" {
			if msg.Data != "unregistered" || !app.ClaimEnrollment("enroll-host") {
				t.Fatal("本人確認後に端末を再登録できない", msg.Data)
			}

			return
		}
	}
}

func TestPausedVerification(t *testing.T) {
	app := New("https://sandwich.example/")
	app.SetPaused(true)
	var reply event
	app.Handle(verification, Window{Reply: func(raw string) {
		if json.Unmarshal([]byte(raw), &reply) != nil {
			t.Error("イベントを読み取れない")
		}
	}})

	if reply.Data != "paused" {
		t.Fatal("受信停止中に本人確認を開始した")
	}
}
