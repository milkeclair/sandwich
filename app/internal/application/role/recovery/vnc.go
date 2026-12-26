package recovery

import (
	"context"
	"errors"
	"io"
	"net"
	"sync"
	"time"
)

type sender interface {
	io.ReadWriteCloser
	CloseWrite() error
}

type screenReader struct{ io.Reader }

// 画面監視が先にソケットを閉じるとWayVNC側からのEOFは届かない。
// 書き込み先の通信エラーと区別するため、ローカルの読み取りだけで判定する。
func (screen screenReader) Read(buf []byte) (int, error) {
	n, err := screen.Reader.Read(buf)
	if errors.Is(err, net.ErrClosed) {
		return n, io.EOF
	}

	return n, err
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

		if _, err := io.Copy(remote, screenReader{local}); err != nil || ctx.Err() != nil {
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
