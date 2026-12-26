package signaling

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func registrationName(ctx context.Context, socket *websocket.Conn) (string, error) {
	_, payload, err := socket.Read(ctx)
	if err != nil {
		return "", err
	}

	var proof struct{ Name string }
	err = json.Unmarshal(payload, &proof)

	return proof.Name, err
}

func TestStartupNickname(t *testing.T) {
	fixture := startupClient(t)
	fixture.client.Nickname = func(context.Context) (string, error) { return "書斎", nil }
	fixture.client.Listen(t.Context())

	select {
	case name := <-fixture.request:
		if name != "書斎" {
			t.Fatal("受付に端末名がない", name)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("起動時の受付が始まらない")
	}
}
