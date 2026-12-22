package signaling

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"sync/atomic"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestDiscardBeforeApproval(t *testing.T) {
	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := pairing.FromKey(public)
	var attempts atomic.Int32
	server := startupServer(&attempts, make(chan struct{}, 1))
	defer server.Close()
	client := New(server.URL + "/")
	defer client.Close()
	client.transport = server.Client().Transport
	client.Receiver = func(context.Context) (*Receiver, error) {
		return &Receiver{Device: device, Sign: func(context.Context, string) (string, error) { return "signed", nil }}, nil
	}
	client.SignHost = testSignature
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
	client.connect(command{ID: "window", Path: "/v2/host/" + device.ID}, Window{Reply: func(raw string) {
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
			if attempts.Load() != 2 {
				t.Fatal("次の受付で確認した要求だけを表示する必要がある", attempts.Load())
			}

			return
		}
	}
}
