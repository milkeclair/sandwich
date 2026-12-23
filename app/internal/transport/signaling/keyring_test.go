package signaling

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/keystore"
)

func TestKeyringStartup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		checks := 0
		client.Receiver = func(context.Context) (*Receiver, error) {
			checks++
			if checks < 3 {
				return nil, keystore.ErrUnavailable
			}

			return nil, nil
		}
		client.Listen(t.Context())
		time.Sleep(3 * time.Second)
		synctest.Wait()

		if checks != 3 {
			t.Fatalf("鍵保管の起動待ちを含む確認回数 = %d", checks)
		}
	})
}

func TestKeyringPause(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		checks := 0
		client.Receiver = func(context.Context) (*Receiver, error) {
			checks++

			return nil, keystore.ErrUnavailable
		}
		client.Listen(t.Context())
		synctest.Wait()
		client.SetPaused(true)
		time.Sleep(time.Minute)
		synctest.Wait()

		if checks != 1 {
			t.Fatal("受信停止後も鍵保管を確認した")
		}
	})
}

func TestKeyringLocked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		defer client.Close()
		checks := 0
		client.Receiver = func(context.Context) (*Receiver, error) {
			checks++

			return nil, keystore.ErrLocked
		}
		client.Listen(t.Context())
		time.Sleep(time.Minute)
		synctest.Wait()

		if checks != 1 {
			t.Fatal("利用を拒否された鍵を再要求した")
		}
	})
}
