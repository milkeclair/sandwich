package signaling

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestEndedStartupStatus(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixture := sharingHost(t, func() {})
		client, send := fixture.client, fixture.send
		var mode string
		client.StartupStatus = func(value string) { mode = value }
		client.Receiver = func(ctx context.Context) (*Receiver, error) {
			<-ctx.Done()

			return nil, ctx.Err()
		}
		send(`{"kind":"end","id":"current"}`)
		synctest.Wait()

		if mode != "starting" {
			t.Fatal("画面が開く前に始まった再受付が通知されない", mode)
		}
	})
}

func TestStartupStatusRevoked(t *testing.T) {
	client, link := pendingHost(t, func() {})
	var mode string
	client.StartupStatus = func(value string) { mode = value }
	client.finish(link, ending{reason: "revoked", notify: link.startup.notify})

	if mode != "idle" {
		t.Fatal("受信端末の失効後に受付終了が通知されない", mode)
	}
}

func TestStatusAfterAttach(t *testing.T) {
	client, link := pendingHost(t, func() {})
	client.StartupStatus = func(string) { t.Error("画面参加後に古い受付の通知が届いた") }
	link.startup.path = "/v2/host/ABCD-EFGH-JKMN"
	client.connect(command{Path: link.startup.path, ID: "window"}, Window{Reply: func(string) {}})
	client.mu.Lock()
	defer client.mu.Unlock()
	client.status(link.startup, "listening")
}

func TestStatusAfterPause(t *testing.T) {
	client, link := pendingHost(t, func() {})
	var mode string
	client.StartupStatus = func(value string) { mode = value }
	client.SetPaused(true)
	client.mu.Lock()
	defer client.mu.Unlock()
	client.status(link.startup, "listening")

	if mode != "idle" {
		t.Fatal("受信停止後に受付が再表示された", mode)
	}
}
