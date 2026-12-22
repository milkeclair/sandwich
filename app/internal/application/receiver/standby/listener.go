// Package standby は通常画面のない間に登録済み端末の復旧要求を受け付ける。
package standby

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func listen(ctx context.Context, file, origin string, check func() error, serve func(context.Context, *peer.Link)) error {
	marker := filepath.Join(filepath.Dir(file), "receiving-stopped")
	available := func() error {
		if !filepath.IsAbs(file) {
			return os.ErrInvalid
		}
		if _, err := os.Lstat(marker); !os.IsNotExist(err) {
			return os.ErrPermission
		}
		return check()
	}
	if err := available(); err != nil {
		return err
	}
	devices := wailsapi.NewDevices(origin)
	defer devices.Close()
	registration, err := devices.Receiver(ctx)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if registration == nil {
		return signaling.ErrRegistration
	}
	signals := signaling.New(origin)
	signals.Receiver = devices.Receiver
	signals.SignHost = devices.SignHost
	signals.Inspect = devices.Inspect
	signals.CanShare = func() bool { return available() == nil }
	signals.Recovery = &signaling.Recovery{Offer: devices.OfferRDP}
	return wait(ctx, signals, serve)
}

func wait(ctx context.Context, signals *signaling.Client, serve func(context.Context, *peer.Link)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	signals.StartupStatus = func(mode string) {
		if mode == "idle" {
			cancel()
		}
	}
	var active sync.Mutex
	signals.Recovery.Serve = func(run context.Context, link *peer.Link) {
		active.Lock()
		defer active.Unlock()
		if ctx.Err() == nil && run.Err() == nil {
			serve(run, link)
		}
	}
	signals.Listen()
	<-ctx.Done()
	signals.Close()
	// 次の受付に端末の占有を渡す前に、標準RDP側の終了も待つ。
	active.Lock()
	defer active.Unlock()
	return ctx.Err()
}
