package signaling

import (
	"context"
	"testing"
	"testing/synctest"
)

func pendingHost(t *testing.T, check func()) (*Client, *connection) {
	t.Helper()
	_, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	client := New("https://example.org/")
	start := &startup{cancel: cancel, restart: func() { client.startListening(t.Context()) }}
	link := &connection{startup: start, cancel: cancel, host: true, request: deliveredRequest}
	client.active = link
	client.startup = start
	client.Receiver = func(context.Context) (*Receiver, error) {
		check()

		return nil, nil
	}
	t.Cleanup(client.Close)

	return client, link
}

func TestStartupCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0
		client, link := pendingHost(t, func() { checks++ })
		client.finish(link, ending{reason: "ended", notify: link.startup.notify})
		synctest.Wait()

		if checks != 1 {
			t.Fatal("取り消し後の受信登録の確認回数", checks)
		}
	})
}

func TestApprovalTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checked := false
		client, link := pendingHost(t, func() { checked = true })
		client.finish(link, ending{reason: "timeout", notify: link.startup.notify})
		synctest.Wait()

		if !checked {
			t.Fatal("承認期限が切れた後に次の受付を開始しない")
		}
	})
}

func TestStartupPaused(t *testing.T) {
	client, link := pendingHost(t, func() { t.Error("受信停止後に受付が復活した") })
	client.SetPaused(true)
	client.finish(link, ending{reason: "ended", notify: link.startup.notify})
}

func TestStartupRevoked(t *testing.T) {
	client, link := pendingHost(t, func() { t.Error("失効した端末で受信再開を試みた") })
	client.finish(link, ending{reason: "revoked", notify: link.startup.notify})
}

func TestStartupHandshake(t *testing.T) {
	client, link := pendingHost(t, func() { t.Error("着信前の認証期限切れで受付を繰り返した") })
	link.request = noRequest
	client.finish(link, ending{reason: "timeout", notify: link.startup.notify})
}

func TestStartupViewerRevoked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0
		client, link := pendingHost(t, func() { checks++ })
		link.startup.notify("starting", "previous")
		client.finish(link, ending{reason: "viewer_revoked", notify: link.startup.notify})
		synctest.Wait()

		if checks != 1 {
			t.Fatal("操作端末の失効後の受信登録の確認回数", checks)
		}
	})
}

func TestPausedViewerRevoked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, link := pendingHost(t, func() { t.Error("受信停止後に受付が復活した") })
		client.SetPaused(true)
		client.finish(link, ending{reason: "viewer_revoked", notify: link.startup.notify})
		synctest.Wait()
	})
}

func TestInvalidHandshake(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, link := pendingHost(t, func() { t.Error("着信前の通信エラーで受付を繰り返した") })
		link.request = noRequest
		client.finish(link, ending{reason: "invalid", notify: link.startup.notify})
		synctest.Wait()
	})
}

func TestInvalidSharing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, link := pendingHost(t, func() { t.Error("共有の終了前に新しく受付を開始した") })
		link.startup.notify("starting", "current")
		client.finish(link, ending{reason: "invalid", notify: link.startup.notify})
		synctest.Wait()
	})
}

func TestInvalidAttached(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, link := pendingHost(t, func() { t.Error("画面への引き継ぎ後に再び受付を開始した") })
		client.startup = nil
		link.startup.attach("current", func(string) {})
		client.finish(link, ending{reason: "invalid", notify: link.startup.notify})
		synctest.Wait()
	})
}

func TestInvalidIncoming(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0
		client, link := pendingHost(t, func() { checks++ })
		client.finish(link, ending{reason: "invalid", notify: link.startup.notify})
		synctest.Wait()

		if checks != 1 {
			t.Fatal("無効な着信を破棄した後の受信登録の確認回数", checks)
		}
	})
}

func TestScreenUnavailable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0
		client, link := pendingHost(t, func() { checks++ })
		client.finish(link, ending{reason: "screen_unavailable", notify: link.startup.notify})
		synctest.Wait()

		if checks != 1 {
			t.Fatal("画面を共有できなかった後の受付再開回数", checks)
		}
	})
}

func TestStartupLease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0
		client, link := pendingHost(t, func() { checks++ })
		link.nonce = "previous"
		link.startup.notify("starting", link.nonce)
		client.finish(link, ending{reason: "failed", notify: link.startup.notify})
		client.complete(link, `{"kind":"expired","id":"previous"}`)
		synctest.Wait()

		if checks != 1 {
			t.Fatal("共有の確認期限が切れた後の受信登録の確認回数", checks)
		}
	})
}

func TestStartupRevokedSharing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, link := pendingHost(t, func() { t.Error("受信端末の失効後に受付が復活した") })
		link.nonce = "previous"
		link.startup.notify("starting", link.nonce)
		client.finish(link, ending{reason: "revoked", notify: link.startup.notify})
		client.complete(link, `{"kind":"revoked","id":"previous"}`)
		synctest.Wait()
	})
}
