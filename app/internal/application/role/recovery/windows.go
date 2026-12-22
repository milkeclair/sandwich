//go:build windows

package recovery

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

// Windows は登録確認の終了に合わせて標準RDPとの通信も終了する。
func Windows(ctx context.Context, link *peer.Link) {
	_ = serve(ctx, link, rdphost.Dial)
}
