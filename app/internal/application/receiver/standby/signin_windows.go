//go:build windows && amd64 && cgo

package standby

import (
	"context"
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/role/recovery"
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

	return listen(ctx, listener{
		endpointGuard: endpointGuard{file: file, origin: origin, check: physicalSignInAvailable},
		configure: func(_ context.Context, devices *wailsapi.Devices) (*signaling.Recovery, error) {
			return &signaling.Recovery{Offer: devices.OfferPhysicalSignIn, Serve: func(run context.Context, link *peer.Link) {
				_ = recovery.ServePhysicalSignIn(run, link)
			}}, nil
		},
	})
}
