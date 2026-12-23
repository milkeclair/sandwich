// Package recovery は照合した復旧接続をこの端末の標準サービスに引き渡す。
package recovery

import (
	"context"
	"io"
	"net"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type dialer func(context.Context) (net.Conn, string, error)

// ServeRDP は照合した接続をWindows標準のRDPへ転送する。
func ServeRDP(ctx context.Context, link *peer.Link, dial dialer) error {
	const startTimeout = 15 * time.Second
	start, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	defer link.Close()

	stream, err := link.Open(start, authentication.RDP)
	if err != nil {
		return err
	}

	local, name, err := dial(start)
	if err != nil {
		return err
	}

	if err = stream.SendName(start, name); err != nil {
		_ = local.Close()

		return err
	}

	// サインインの入力を待つ間に、接続開始用の期限で切断しない。
	cancel()
	transfer(ctx, stream, local)

	return ctx.Err()
}

func transfer(ctx context.Context, remote, local io.ReadWriteCloser) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var finished sync.WaitGroup
	copyTo := func(dst, src io.ReadWriteCloser) {
		_, _ = io.Copy(dst, src)
		cancel()
	}
	finished.Go(func() { copyTo(remote, local) })
	finished.Go(func() { copyTo(local, remote) })
	<-ctx.Done()
	// 片方向が終了しても、もう一方は読み書きで待機している場合がある。
	_ = local.Close()
	_ = remote.Close()
	finished.Wait()
}
