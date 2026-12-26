//go:build linux && !android

package systemd

import (
	"context"
	"os"

	"golang.org/x/sys/unix"
)

// VerifySelf は起動したプロセス自身を登録サービスの主プロセスと照合する。
func VerifySelf(ctx context.Context) error {
	pid := os.Getpid()

	descriptor, err := unix.PidfdOpen(pid, 0)
	if err != nil {
		return err
	}

	defer func() { _ = unix.Close(descriptor) }()

	caller := Process{PID: pid, UID: os.Geteuid(), Descriptor: descriptor}

	return caller.VerifyReceiver(ctx)
}
