//go:build linux && !android

package wayvnc

import (
	"context"
	"io"
	"net"
	"os"
	"time"
)

const (
	streamRequest      byte = 3
	bridgeTimeout           = 10 * time.Second
	streamDrainTimeout      = 3 * time.Second
)

// RequestStream は照合済みの画面プロセスに、今回の着信用の接続を要求する。
func (g Greeter) RequestStream(ctx context.Context, accept func(context.Context) (*net.UnixConn, error)) (net.Conn, error) {
	if deadline, ok := ctx.Deadline(); ok {
		if err := g.Conn.SetWriteDeadline(deadline); err != nil {
			return nil, err
		}

		defer func() { _ = g.Conn.SetWriteDeadline(time.Time{}) }()
	}

	if _, err := g.Conn.Write([]byte{streamRequest}); err != nil {
		_ = g.Conn.Close()

		return nil, err
	}

	raw, err := accept(ctx)
	if err != nil {
		// 遅れて届いた接続を次の要求に使わない。
		_ = g.Conn.Close()

		return nil, err
	}

	conn, err := g.authorizeStream(ctx, raw)
	if err != nil {
		_ = raw.Close()
		_ = g.Conn.Close()
	}

	return conn, err
}

func (g Greeter) authorizeStream(ctx context.Context, raw *net.UnixConn) (net.Conn, error) {
	if err := sameProcess(g.Conn, raw); err != nil {
		return nil, err
	}

	owner, err := peerProcess(g.Conn)
	if err != nil {
		return nil, err
	}

	defer func() { _ = owner.Close() }()

	conn, err := g.authorize(ctx, raw)
	if err != nil {
		return nil, err
	}

	if exited(owner.Fd()) {
		_ = conn.Close()

		return nil, os.ErrProcessDone
	}

	return conn, nil
}

func sameProcess(first, next *net.UnixConn) error {
	owner, err := credentials(first)
	if err != nil {
		return err
	}

	caller, err := credentials(next)
	if err != nil {
		return err
	}

	if owner.Pid <= 0 || owner.Pid != caller.Pid || owner.Uid != caller.Uid {
		return os.ErrPermission
	}

	return nil
}

// RelayGreeter は認証済みの登録サービスから要求されたときだけ、ローカルの画面を渡す。
func (s *Socket) RelayGreeter(ctx context.Context, control *net.UnixConn, dial func(context.Context) (*net.UnixConn, error)) error {
	for {
		if err := expectService(ctx, control, streamRequest); err != nil {
			return err
		}

		if err := s.relayStream(ctx, dial); err != nil {
			return err
		}
	}
}

func (s *Socket) relayStream(ctx context.Context, dial func(context.Context) (*net.UnixConn, error)) error {
	check, cancel := context.WithTimeout(ctx, bridgeTimeout)
	defer cancel()

	local, err := s.DialGreeter(check)
	if err != nil {
		return err
	}

	defer func() { _ = local.Close() }()

	stream, err := dial(check)
	if err != nil {
		return err
	}

	defer func() { _ = stream.Close() }()

	if err := VerifyService(check, stream); err != nil {
		return err
	}

	relayStream(ctx, stream, local)

	return ctx.Err()
}

func relayStream(ctx context.Context, stream *net.UnixConn, local net.Conn) {
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		_ = local.Close()
		_ = stream.Close()
	})
	defer stop()

	go func() {
		defer close(done)

		_, err := io.Copy(local, stream)

		writer, halfClose := local.(interface{ CloseWrite() error })
		if err != nil || !halfClose || writer.CloseWrite() != nil {
			_ = local.Close()
		}
	}()

	// OS認証の応答がまだ残っている間は、片側の書き込み終了だけを相手に伝える。
	if _, err := io.Copy(stream, local); err == nil && stream.CloseWrite() == nil {
		select {
		case <-done:
		case <-ctx.Done():
		case <-time.After(streamDrainTimeout):
		}
	}

	_ = stream.Close()
	_ = local.Close()
	<-done
}
