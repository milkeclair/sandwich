package signaling

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coder/websocket"
)

func enrollmentClient(t *testing.T, reason string) *Client {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		socket, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}

		_ = socket.Close(websocket.StatusPolicyViolation, reason)
	}))
	t.Cleanup(server.Close)
	client := New(server.URL + "/")
	t.Cleanup(client.Close)
	client.transport = server.Client().Transport
	client.credential = ticket
	events := make(chan event, 8)
	client.Handle(`{"ID":"12345678-1234-4234-8234-123456789012","Action":"connect","Path":"/v2/host/ABCD-EFGH-JKMN"}`, Window{Reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Error("イベントの解析に失敗")
		}

		events <- msg
	}})

	for {
		msg := next(t, events)
		if msg.Kind == "close" {
			if msg.Data != reason {
				t.Fatal(msg.Data)
			}

			return client
		}
	}
}

func TestOnce(t *testing.T) {
	client := enrollmentClient(t, "unregistered")
	if !client.ClaimEnrollment("enroll-host") || client.ClaimEnrollment("enroll-host") {
		t.Fatal("未登録通知から1回だけ登録できない")
	}
}

func TestDeniedEnrollment(t *testing.T) {
	if enrollmentClient(t, "denied").ClaimEnrollment("enroll-host") {
		t.Fatal("拒否後に登録を許可した")
	}
}

func TestLogoutEnrollment(t *testing.T) {
	client := enrollmentClient(t, "unregistered")
	if err := client.Logout(); err != nil {
		t.Fatal(err)
	}

	if client.ClaimEnrollment("enroll-host") {
		t.Fatal("ログアウト後も登録を許可した")
	}
}

func TestEnrollmentRole(t *testing.T) {
	client := enrollmentClient(t, "unregistered")
	if client.ClaimEnrollment("enroll") {
		t.Fatal("受信用の通知で操作側の登録を受理した")
	}
}

func TestViewerEnrollment(t *testing.T) {
	client := Client{enrollment: "enroll"}
	if client.ClaimEnrollment("enroll-host") {
		t.Fatal("操作側の通知で受信登録を受理した")
	}

	if !client.ClaimEnrollment("enroll") {
		t.Fatal("元の登録要求が失われた")
	}
}
