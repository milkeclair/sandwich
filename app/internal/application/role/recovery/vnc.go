package recovery

import (
	"context"
	"io"
	"net"
	"sync"
	"time"
)

type sender interface {
	io.ReadWriteCloser
	CloseWrite() error
}

func relay(ctx context.Context, remote sender, local net.Conn) {
	const drainTimeout = 3 * time.Second
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var finished sync.WaitGroup
	finished.Go(func() {
		defer cancel()
		_, _ = io.Copy(local, remote)
	})
	finished.Go(func() {
		defer cancel()

		if _, err := io.Copy(remote, local); err != nil {
			return
		}

		// 認証拒否の直後にWayVNCが閉じても、最後の応答を読む前に通信全体を切らない。
		if remote.CloseWrite() != nil {
			return
		}

		select {
		case <-ctx.Done():
		case <-time.After(drainTimeout):
		}
	})
	<-ctx.Done()
	_ = local.Close()
	_ = remote.Close()
	finished.Wait()
}
