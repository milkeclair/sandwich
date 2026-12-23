package signaling

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestStoppedListener(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := New("https://example.org/")
		client.Receiver = func(ctx context.Context) (*Receiver, error) {
			<-ctx.Done()

			return nil, ctx.Err()
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		client.Listen(ctx)
		synctest.Wait()
		cancel()
		synctest.Wait()

		if client.startup != nil {
			t.Fatal("サービスが停止しても端末登録の確認が終わらない")
		}
	})
}
