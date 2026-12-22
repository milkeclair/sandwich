//go:build windows

package standby

import (
	"context"
	"errors"
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

// Run は受信登録と標準RDPの利用条件を確認できるときだけ受付を開始する。
func Run(ctx context.Context, file, origin string) error {
	if !batch() {
		return os.ErrPermission
	}
	return listen(ctx, listener{file: file, origin: origin, check: available, configure: func(devices *wailsapi.Devices) *signaling.Recovery {
		return &signaling.Recovery{Offer: devices.OfferRDP, Serve: recovery.Windows}
	}})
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
