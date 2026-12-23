package signaling

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestViewerDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		link := &connection{}
		client := Client{active: link}
		notices := make(chan string, 1)
		client.renew(link, func(_, reason string) { notices <- reason })
		client.active = nil
		time.Sleep(121 * time.Second)
		synctest.Wait()

		select {
		case reason := <-notices:
			if reason != "expired" {
				t.Fatal(reason)
			}
		default:
			t.Fatal("仲介通信の終了後に確認期限が消えた")
		}
	})
}

func TestViewerRenewal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		link := &connection{}
		client := Client{active: link}
		notify := func(_, reason string) { t.Errorf("更新前の期限で停止した %s", reason) }
		client.renew(link, notify)
		time.Sleep(time.Minute)
		client.renew(link, notify)
		time.Sleep(61 * time.Second)
		client.stopViewing()
	})
}

func TestViewerClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		link := &connection{id: "12345678-1234-4234-8234-123456789012"}
		client := Client{active: link}
		client.renew(link, func(_, reason string) { t.Errorf("切断後に通知した %s", reason) })
		client.active = nil
		client.Handle(`{"Action":"close","ID":"12345678-1234-4234-8234-123456789012"}`, Window{})
		time.Sleep(121 * time.Second)
	})
}

func TestPreviousViewer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		old := &connection{}
		client := Client{active: old}
		client.renew(old, func(_, reason string) { t.Errorf("前の接続の期限で停止した %s", reason) })
		time.Sleep(time.Minute)
		next := &connection{}
		client.active = next
		client.renew(next, func(_, reason string) { t.Errorf("新しい接続を停止した %s", reason) })
		time.Sleep(61 * time.Second)
		client.stopViewing()
	})
}
