package signaling

import (
	"context"
	"crypto/ed25519"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestLoginRegistered(t *testing.T) {
	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	var attempts atomic.Int32
	request := make(chan struct{}, 1)
	server := startupServer(&attempts, request)
	defer server.Close()
	client := New(server.URL + "/")
	defer client.Close()
	client.transport = server.Client().Transport
	client.SignHost = testSignature
	client.Inspect = inspectTest

	client.Receiver = func(context.Context) (*Receiver, error) {
		return &Receiver{Device: pairing.FromKey(public), Sign: func(context.Context, string) (string, error) { return "signed", nil }}, nil
	}
	if !client.Resume() {
		t.Fatal("受信登録を復元できません")
	}

	select {
	case <-request:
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
