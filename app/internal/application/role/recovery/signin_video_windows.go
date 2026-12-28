//go:build windows && amd64 && cgo

package recovery

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
)

// EncodeLocalPhysicalSignInVideo は専用サービスから映像を取得し、受信側の権限で圧縮する。
func EncodeLocalPhysicalSignInVideo(ctx context.Context, screen capture.Display, send func([]byte) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	local, err := winconsole.DialPhysicalSignInReceiver()
	if err != nil {
		return err
	}
	return EncodePhysicalSignInVideo(ctx, local, screen, send)
}
