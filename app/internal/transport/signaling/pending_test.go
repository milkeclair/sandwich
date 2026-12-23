package signaling

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestStartupExpiry(t *testing.T) {
	start := &startup{}
	start.notify("message", `{"type":"ready"}`)
	start.notify("message", `{"type":"request"}`)
	start.notify("close", "revoked")
	var received []event
	start.attach("view", func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Fatal("通知を解析できない")
		}

		received = append(received, msg)
	})

	if len(received) != 1 || received[0].Data != "revoked" {
		t.Fatal("登録失効後に過去の着信が届いた")
	}
}

func TestStartupUnregistered(t *testing.T) {
	app := New("https://sandwich.example/")
	defer app.Close()
	app.Receiver = func(context.Context) (*Receiver, error) { return nil, nil }
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	app.startup = &startup{cancel: cancel}
	app.listen(ctx, app.startup, 0)

	if app.Busy() || ctx.Err() == nil {
		t.Fatal("受信登録がないのに接続を開始した")
	}
}

func TestStartupClose(t *testing.T) {
	app := New("https://sandwich.example/")
	requested := make(chan struct{})
	done := make(chan struct{})
	app.Receiver = func(ctx context.Context) (*Receiver, error) {
		close(requested)
		<-ctx.Done()
		close(done)

		return nil, ctx.Err()
	}
	app.Listen(t.Context())

	select {
	case <-requested:
	case <-time.After(time.Second):
		t.Fatal("受信登録を確認できない")
	}

	app.Close()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("終了後も登録確認が残った")
	}
}

func TestStartupRetry(t *testing.T) {
	start := &startup{}
	start.notify("open", "")
	start.notify("message", `{"type":"ready"}`)
	start.notify("retry", "1")
	var received []event
	start.attach("view", func(raw string) {
		var msg event
		if json.Unmarshal([]byte(raw), &msg) != nil {
			t.Fatal("通知を解析できない")
		}

		received = append(received, msg)
	})

	if len(received) != 1 || received[0].Kind != "retry" {
		t.Fatal("再接続の待機中に古い受付状態が届いた")
	}
}

func TestStartupTimeout(t *testing.T) {
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	app := New("https://sandwich.example/")
	app.startup = &startup{cancel: cancel}
	app.active = &connection{startup: app.startup, cancel: cancel, host: true}
	app.startup.notify("message", `{"type":"request"}`)
	app.finish(app.active, ending{reason: "timeout", notify: func(string, string) { t.Fatal("期限切れの着信を画面に渡した") }})

	if app.startup != nil {
		t.Fatal("次の受付に古い要求が残った")
	}
}
