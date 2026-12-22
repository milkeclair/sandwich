package signaling

import (
	"testing"
	"testing/synctest"
)

func sharingHost(t *testing.T, check func()) (*Client, *connection, func(string)) {
	t.Helper()
	client, link := pendingHost(t, check)
	link.nonce = "current"
	link.notify = link.startup.notify
	var send func(string)
	client.Start = func(_ string, reply func(string)) { send = reply }
	client.Begin(link.nonce)

	if send == nil {
		t.Fatal("共有準備を開始できない")
	}

	send(`{"kind":"active","id":"current"}`)

	return client, link, send
}

func TestEndAfterSignaling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0
		client, link, send := sharingHost(t, func() { checks++ })
		client.finish(link, ending{reason: "ended", notify: link.startup.notify})
		send(`{"kind":"end","id":"current"}`)
		synctest.Wait()

		if checks != 1 {
			t.Fatal("仲介通信が先に終了した場合の次の受付回数", checks)
		}
	})
}

func TestEndBeforeSignaling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0
		client, link, send := sharingHost(t, func() { checks++ })
		send(`{"kind":"end","id":"current"}`)
		client.finish(link, ending{reason: "ended", notify: link.startup.notify})
		synctest.Wait()

		if checks != 1 {
			t.Fatal("共有が先に終了した場合の次の受付回数", checks)
		}
	})
}

func TestLostBeforeWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		checks := 0
		_, _, send := sharingHost(t, func() { checks++ })
		send(`{"kind":"lost","id":"current"}`)
		synctest.Wait()

		if checks != 1 {
			t.Fatal("通信断後の次の受付回数", checks)
		}
	})
}

func TestRevokedThenEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, link, send := sharingHost(t, func() { t.Error("受信端末失効後に再開した") })
		client.finish(link, ending{reason: "revoked", notify: link.startup.notify})
		send(`{"kind":"end","id":"current"}`)
		synctest.Wait()
	})
}

func TestPausedThenEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, _, send := sharingHost(t, func() { t.Error("停止後に再開した") })
		client.SetPaused(true)
		send(`{"kind":"end","id":"current"}`)
		synctest.Wait()
	})
}

func TestEndAfterAttach(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, link, send := sharingHost(t, func() { t.Error("画面とGoが二重に再開した") })
		link.startup.path = "/v2/host/ABCD-EFGH-JKMN"
		delivered := 0
		client.connect(command{Path: link.startup.path, ID: "window"}, Window{Reply: func(string) { delivered++ }})
		delivered = 0
		send(`{"kind":"end","id":"current"}`)
		synctest.Wait()

		if delivered != 1 {
			t.Fatal("参加した画面への終了通知の回数", delivered)
		}
	})
}

func TestStaleWindowEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, _, send := sharingHost(t, func() { t.Error("別の共有の終了通知で受付を開始した") })
		send(`{"kind":"end","id":"previous"}`)
		synctest.Wait()
	})
}
