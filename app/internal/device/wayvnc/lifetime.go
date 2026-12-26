//go:build linux && !android

package wayvnc

import (
	"context"
	"net"
	"os"
	"time"
)

// Greeter はOSから受け取った接続と、ログイン画面に指定されたユーザー。
type Greeter struct {
	Conn    *net.UnixConn
	UID     int
	Allowed func(context.Context) error
}

// Watch は前面セッションか相手が終了した時点で復旧受付を取り消す。
// 照合専用の通信路なので、応答後に余分なデータが届いた場合も終了する。
func (g Greeter) Watch(ctx context.Context, stop context.CancelFunc) error {
	if stop == nil {
		return os.ErrInvalid
	}

	conn, err := g.authorize(ctx, g.Conn)
	if err != nil {
		return err
	}

	go watchOwner(ctx, conn, stop)

	return nil
}

func (g Greeter) authorize(ctx context.Context, raw *net.UnixConn) (net.Conn, error) {
	if g.Allowed == nil {
		return nil, os.ErrInvalid
	}

	const limit = 10 * time.Second
	check, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	conn, err := verifyGreeter(check, raw, g.UID)
	if err != nil {
		return nil, err
	}

	// 最終応答を先に送ると、権限を撤回済みでも画面側に成功が表示される。
	if err := g.Allowed(check); err != nil {
		_ = conn.Close()

		return nil, err
	}

	if _, err := conn.Write([]byte{verified}); err != nil {
		_ = conn.Close()

		return nil, err
	}

	return conn, nil
}

func watchOwner(ctx context.Context, conn net.Conn, stop context.CancelFunc) {
	defer stop()
	defer func() { _ = conn.Close() }()
	closeOnStop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer closeOnStop()

	var extra [1]byte
	_, _ = conn.Read(extra[:])
}
