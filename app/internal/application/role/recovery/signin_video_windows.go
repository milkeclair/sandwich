//go:build windows && amd64 && cgo

package recovery

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/winconsole"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

// ServePhysicalSignIn は照合済みの端末間接続へログイン前の映像を送る。
func ServePhysicalSignIn(ctx context.Context, link *peer.Link) error {
	defer link.Close()
	start, cancel := context.WithTimeout(ctx, 15*time.Second)
	stream, err := link.Open(start, authentication.PhysicalSignIn)
	cancel()
	if err != nil {
		return err
	}

	return EncodeLocalPhysicalSignInVideo(ctx, capture.Display{}, func(encoded []byte) error {
		return stream.SendPhysicalSignInFrame(ctx, encoded, time.Second/capture.PhysicalSignInFPS)
	})
}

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
