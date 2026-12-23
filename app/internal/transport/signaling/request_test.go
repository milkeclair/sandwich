package signaling

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

func TestDiscardBeforeApproval(t *testing.T) {
	fixture := startupClient(t)
	client := fixture.client

	var first string
	client.Inspect = func(ctx context.Context, local string, msg Incoming) (authentication.Proof, Decision, error) {
		if first == "" {
			first = local

			return authentication.Proof{}, Decision{}, ErrRegistration
		}

		if first == local {
			t.Error("次の着信で前の受付の識別子を再利用した")
		}

		return inspectTest(ctx, local, msg)
	}
	events := make(chan event, 12)
	client.connect(command{ID: "window", Path: "/v2/host/" + fixture.device.ID}, Window{Reply: func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Error("通知を読み取れない")
		}

		events <- msg
	}})

	for {
		msg := next(t, events)
		if msg.Kind == "close" {
			t.Fatal("着信の照合失敗で受付まで終了した", msg.Data)
		}

		if msg.Kind == "message" && msg.Data == `{"type":"request"}` {
			if fixture.attempts.Load() != 2 {
				t.Fatal("次の受付で確認した要求だけを表示する必要がある", fixture.attempts.Load())
			}

			return
		}
	}
}
