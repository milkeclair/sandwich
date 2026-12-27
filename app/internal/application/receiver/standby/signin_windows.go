//go:build windows && amd64 && cgo

package standby

import (
	"context"
	"errors"
	"os"
	"sync/atomic"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
	"golang.org/x/sys/windows"
)

// RunPhysicalSignIn は専用の起動設定で選ばれた場合だけ、物理サインインの復旧を受け付ける。
func RunPhysicalSignIn(ctx context.Context, file, origin string) error {
	var session uint32
	if !batch() || windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session) != nil || session != 0 {
		return os.ErrPermission
	}

	var serving atomic.Bool
	check := func() error {
		err := physicalSignInAvailable()
		if errors.Is(err, rdphost.ErrSignedIn) && serving.Load() {
			return errSwitching
		}

		return err
	}

	endpoint := endpointGuard{file: file, origin: origin, check: check}

	return listen(ctx, listener{
		endpointGuard: endpoint,
		configure: func(_ context.Context, devices *wailsapi.Devices) (*signaling.Recovery, error) {
			return &signaling.Recovery{Offer: devices.OfferPhysicalSignIn, Serve: func(run context.Context, link *peer.Link) {
				serving.Store(true)
				defer serving.Store(false)
				_ = recovery.ServePhysicalSignIn(run, link)
			}}, nil
		},
	})
}
