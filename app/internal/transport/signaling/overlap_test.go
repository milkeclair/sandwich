package signaling

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestLoginOverlap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		started := time.Now()
		expected := &Receiver{}
		client.Receiver = func(context.Context) (*Receiver, error) {
			if time.Since(started) < 6*time.Second {
				time.Sleep(5 * time.Second)

				return nil, ErrHandoff
			}

			return expected, nil
		}

		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		actual, err := client.lookup(ctx, true)
		if err != nil || actual != expected {
			t.Fatal("前の受付が終了した後に登録を確認できません", time.Since(started), err)
		}
	})
}

func TestLoginOccupied(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		client.Receiver = func(context.Context) (*Receiver, error) { return nil, ErrHandoff }
		started := time.Now()

		if client.Resume() || time.Since(started) != time.Minute {
			t.Fatal("ログイン時の準備期限を守れません", time.Since(started))
		}
	})
}

func TestLoginPause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		calls := 0
		client.Receiver = func(context.Context) (*Receiver, error) {
			calls++

			if calls == 1 {
				return nil, ErrHandoff
			}

			return nil, nil
		}

		if client.Resume() || calls != 2 {
			t.Fatal("引き継ぎ中に保存された受信停止を反映できません", calls)
		}
	})
}

func TestNormalOverlap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		client.Receiver = func(context.Context) (*Receiver, error) { return nil, ErrHandoff }
		started := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		_, err := client.lookup(ctx, false)
		if !errors.Is(err, ErrHandoff) || time.Since(started) != 0 {
			t.Fatal("通常起動の占有待ちを繰り返しました", err)
		}
	})
}

func TestLoginDuplicate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		client.Receiver = func(context.Context) (*Receiver, error) { return nil, ErrInUse }
		started := time.Now()

		if client.Resume() || time.Since(started) != 0 {
			t.Fatal("起動済みの通常アプリの終了を待ちました")
		}
	})
}
