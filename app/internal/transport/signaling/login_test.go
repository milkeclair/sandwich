package signaling

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
)

func TestLoginRegistered(t *testing.T) {
	fixture := startupClient(t)
	client := fixture.client

	if !client.Resume() {
		t.Fatal("受信登録を復元できません")
	}

	select {
	case <-fixture.request:
	case <-time.After(5 * time.Second):
		t.Fatal("受信登録から受付を開始できません")
	}

	if client.Resume() {
		t.Fatal("同じ登録で二度受信を開始しました")
	}
}

func TestLoginStopped(t *testing.T) {
	client := New("https://example.org/")
	defer client.Close()
	client.SetPaused(true)

	client.Receiver = func(context.Context) (*Receiver, error) {
		t.Fatal("受信停止中に端末鍵を要求しました")

		return nil, nil
	}
	if client.Resume() {
		t.Fatal("受信停止中に起動しました")
	}
}

func TestLoginNoRegistration(t *testing.T) {
	client := New("https://example.org/")
	defer client.Close()

	client.Receiver = func(context.Context) (*Receiver, error) { return nil, nil }
	if client.Resume() {
		t.Fatal("未登録の端末で起動しました")
	}
}

func TestLoginKeystore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		calls := 0
		client.Receiver = func(context.Context) (*Receiver, error) {
			calls++
			if calls == 1 {
				return nil, keystore.ErrUnavailable
			}

			return nil, keystore.ErrLocked
		}

		before := time.Now()
		if client.Resume() || calls != 2 || time.Since(before) != time.Second {
			t.Fatal("鍵保管の起動待ちと利用拒否を区別できません", calls)
		}
	})
}

func TestLoginUnavailable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		client.Receiver = func(context.Context) (*Receiver, error) { return nil, keystore.ErrUnavailable }
		time.AfterFunc(2*time.Minute, client.Close)

		before := time.Now()
		if client.Resume() || time.Since(before) > time.Minute {
			t.Fatal("鍵保管庫の準備を画面なしで待ち続けました")
		}
	})
}

func TestLoginAttach(t *testing.T) {
	client := startupClient(t).client
	if !client.Resume() {
		t.Fatal("受信登録を復元できません")
	}

	var attached bool
	client.AfterLookup(func(attach bool) { attached = attach })

	if !attached {
		t.Fatal("起動時に開始した受付を画面へ引き継げません")
	}
}

func TestLookupAttach(t *testing.T) {
	client := startupClient(t).client
	client.mu.Lock()
	ctx, start := client.reserve(t.Context())
	client.mu.Unlock()

	ready := make(chan bool, 1)
	client.AfterLookup(func(attach bool) { ready <- attach })

	if !client.listen(ctx, start, 0) {
		t.Fatal("登録済みの受付が開始できません")
	}

	select {
	case attach := <-ready:
		if !attach {
			t.Fatal("登録確認前に開いた画面が再接続を始めました")
		}
	default:
		t.Fatal("登録確認を待つ画面に通知がありません")
	}
}

func TestLoginLateKeyring(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		started := time.Now()
		client.Receiver = func(context.Context) (*Receiver, error) {
			if time.Since(started) < 34*time.Second {
				return nil, keystore.ErrUnavailable
			}

			return nil, keystore.ErrLocked
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		_, err := client.lookup(ctx, true)
		if !errors.Is(err, keystore.ErrLocked) {
			t.Fatal("起動期限の後半に準備できた鍵保管庫の応答を取得できません", err)
		}
	})
}
