//go:build linux && !android

package wayvnc

import (
	"context"
	"net"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/systemd"
)

// readService は応答元のプロセスが指定サービスの今回の起動に属するときだけ先頭の1バイトを返す。
// 呼び出し側は応答が届く前にSO_PASSCREDとSO_PASSPIDFDを有効にする。
func readService(ctx context.Context, conn *net.UnixConn) (byte, error) {
	if conn == nil {
		return 0, os.ErrPermission
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	// ソケットを作成したsystemdと、応答を書いたサービスの所有者は異なる。
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	reply, err := readReply(conn)
	if err != nil {
		return 0, err
	}
	defer reply.close()

	if reply.handle < 0 {
		return 0, os.ErrPermission
	}

	caller := systemd.Process{PID: int(reply.writer.Pid), UID: int(reply.writer.Uid), Descriptor: int(reply.handle)}
	if err := caller.VerifyReceiver(ctx); err != nil {
		return 0, err
	}

	if exited(uintptr(reply.handle)) {
		return 0, os.ErrProcessDone
	}

	return reply.value, nil
}
