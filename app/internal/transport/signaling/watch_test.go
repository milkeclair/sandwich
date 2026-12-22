package signaling

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestRevokedLease(t *testing.T) {
	_, cancel := context.WithCancel(t.Context())
	defer cancel()
	link := &connection{cancel: cancel}
	client := Client{active: link}
	defer client.Close()
	notify := func(string, string) {}
	client.renew(link, notify)
	client.finish(link, ending{reason: "revoked", notify: notify})

	if client.viewing != nil {
		t.Fatal("登録失効後も操作側の期限が残っています")
	}
}

type viewerFixture struct {
	client *Client
	link   *connection
	ctx    context.Context
}

func watchedViewer(t *testing.T) viewerFixture {
	t.Helper()
	link := &connection{nonce: "local", id: "12345678-1234-4234-8234-123456789012", cancel: func() {}}
	client := &Client{active: link}
	t.Cleanup(client.Close)
	client.renew(link, func(string, string) {})
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	if !client.WatchViewer(link.nonce, cancel) {
		t.Fatal("操作側の接続に登録できません")
	}

	return viewerFixture{client: client, link: link, ctx: ctx}
}

func TestWatchRenew(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixture := watchedViewer(t)
		client, link, ctx := fixture.client, fixture.link, fixture.ctx
		time.Sleep(time.Minute)
		client.renew(link, func(string, string) {})
		time.Sleep(61 * time.Second)
		synctest.Wait()

		if ctx.Err() != nil {
			t.Fatal("更新前の期限で操作が停止しました")
		}
	})
}

func TestWatchExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixture := watchedViewer(t)
		client, link, ctx := fixture.client, fixture.link, fixture.ctx
		client.finish(link, ending{reason: "failed", notify: func(string, string) {}})
		time.Sleep(119 * time.Second)

		if ctx.Err() != nil {
			t.Fatal("通信断で期限前に操作が停止しました")
		}

		time.Sleep(2 * time.Second)
		synctest.Wait()

		if ctx.Err() == nil {
			t.Fatal("画面の応答がないと操作が続きます")
		}
	})
}

func TestWatchLate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fixture := watchedViewer(t)
		client, link := fixture.client, fixture.link
		time.Sleep(121 * time.Second)
		synctest.Wait()
		client.renew(link, func(string, string) {})

		if client.WatchViewer(link.nonce, func() {}) {
			t.Fatal("遅れて届いた更新で操作が復活しました")
		}
	})
}

func TestWatchRevoke(t *testing.T) {
	fixture := watchedViewer(t)
	client, link, ctx := fixture.client, fixture.link, fixture.ctx
	client.finish(link, ending{reason: "revoked", notify: func(string, string) {}})

	if ctx.Err() == nil {
		t.Fatal("失効時に操作が終了しません")
	}
}

func TestWatchClose(t *testing.T) {
	fixture := watchedViewer(t)
	client, ctx := fixture.client, fixture.ctx
	client.Handle(`{"Action":"close","ID":"12345678-1234-4234-8234-123456789012"}`, Window{})

	if ctx.Err() == nil {
		t.Fatal("切断時に操作が終了しません")
	}
}

func TestWatchReplace(t *testing.T) {
	fixture := watchedViewer(t)
	client, ctx := fixture.client, fixture.ctx
	client.active = &connection{nonce: "next", cancel: func() {}}
	client.renew(client.active, func(string, string) {})

	if ctx.Err() == nil {
		t.Fatal("前の操作が残っています")
	}

	if client.WatchViewer("local", func() {}) {
		t.Fatal("前の操作が次の接続に登録されました")
	}
}

func TestWatchDuplicate(t *testing.T) {
	fixture := watchedViewer(t)

	client, link := fixture.client, fixture.link
	if client.WatchViewer(link.nonce, func() {}) {
		t.Fatal("停止先が上書きされました")
	}
}
