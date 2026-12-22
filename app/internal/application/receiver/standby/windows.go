//go:build windows

package standby

import (
	"context"
	"errors"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

// Windows は受信登録と標準RDPの利用条件を確認できるときだけ受付を開始する。
func Windows(ctx context.Context, file, origin string) error {
	return listen(ctx, file, origin, available, recovery.Windows)
}

func available() error {
	if err := rdphost.Check(); err != nil {
		return err
	}
	err := rdphost.Console()
	if errors.Is(err, rdphost.ErrUnavailable) {
		return errSwitching
	}
	return err
}
