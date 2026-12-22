//go:build windows

package standby

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

// Windows は受信登録と標準RDPの利用条件を確認できるときだけ受付を開始する。
func Windows(ctx context.Context, file, origin string) error {
	return listen(ctx, file, origin, rdphost.Check, recovery.Windows)
}
