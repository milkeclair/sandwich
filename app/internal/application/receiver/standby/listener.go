// Package standby は通常画面のない間に登録済み端末の復旧要求を受け付ける。
package standby

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

type endpointGuard struct {
	file, origin string
	check        func() error
}

func (endpoint endpointGuard) marker() string {
	return filepath.Join(filepath.Dir(endpoint.file), "receiving-stopped")
}

func guard(endpoint endpointGuard) func() error {
	file, origin, check := endpoint.file, endpoint.origin, endpoint.check
	marker := endpoint.marker()

	return func() error {
		if !filepath.IsAbs(file) {
			return os.ErrInvalid
		}

		if _, err := os.Lstat(marker); !os.IsNotExist(err) {
			return os.ErrPermission
		}

		info, err := os.Lstat(file)
		if err != nil || !info.Mode().IsRegular() {
			return os.ErrPermission
		}

		raw, err := os.ReadFile(file)
		if err != nil || origin == "" || signaling.Address(string(raw)) != origin {
			return os.ErrPermission
		}

		return check()
	}
}

type listener struct {
	endpointGuard
	configure func(context.Context, *wailsapi.Devices) (*signaling.Recovery, error)
}

// Run はOSの受付条件を確認してから、登録済みの端末向けに受付を開始する。
func Run(ctx context.Context, file, origin string) error {
	config, closeSocket, err := prepareListener()
	if err != nil {
		return err
	}

	if closeSocket != nil {
		defer closeSocket()
	}

	config.file, config.origin = file, origin

	return listen(ctx, config)
}

func listen(ctx context.Context, config listener) error {
	available := guard(config.endpointGuard)
	if err := prepare(ctx, available); err != nil {
		return err
	}

	devices, err := wailsapi.OpenStandby(ctx, config.origin, config.marker())
	if err != nil {
		return err
	}
	defer devices.Close()

	if err := checkRegistration(ctx, devices.Standby); err != nil {
		return err
	}

	signals := signaling.New(config.origin)
	signals.Receiver = devices.Standby
	signals.SignHost = devices.SignHost
	signals.Inspect = devices.InspectRecovery
	signals.CanShare = func() bool { return available() == nil }

	signals.Recovery, err = config.configure(ctx, devices)
	if err != nil {
		return err
	}

	return wait(ctx, signals, available)
}

func checkRegistration(ctx context.Context, lookup func(context.Context) (*signaling.Receiver, error)) error {
	registration, err := lookup(ctx)
	if err != nil {
		return err
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	if registration == nil {
		return signaling.ErrRegistration
	}

	return nil
}

// OS起動時にはサービスと画面が順に用意される。待つ間は通常アプリの受付を占有しない。
func prepare(ctx context.Context, available func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	err := available()
	for _, delay := range [...]time.Duration{time.Second, 2 * time.Second, 4 * time.Second} {
		if !errors.Is(err, rdphost.ErrStopped) && !errors.Is(err, errSwitching) {
			break
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			err = available()
		}
	}

	return err
}

func wait(ctx context.Context, signals *signaling.Client, available func() error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	signals.StartupStatus = func(mode string) {
		if mode == "idle" {
			cancel()
		}
	}
	var active sync.Mutex
	serve := signals.Recovery.Serve
	signals.Recovery.Serve = func(run context.Context, link *peer.Link) {
		active.Lock()
		defer active.Unlock()

		if ctx.Err() == nil && run.Err() == nil && available() == nil {
			serve(run, link)
		}
	}
	signals.Listen(ctx)
	err := monitor(ctx, func() error {
		err := available()
		if err != nil && !errors.Is(err, errSwitching) {
			return err
		}

		// 着信がない間も、最後の許可が取り消されたら受付の占有を返す。
		return checkRegistration(ctx, signals.Receiver)
	})
	cancel()
	signals.Close()
	// 次の受付に端末の占有を渡す前に、画面の中継の終了も待つ。
	active.Lock()
	defer active.Unlock()

	return err
}

func monitor(ctx context.Context, available func() error) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			err := available()
			// RDPへの切り替え中は物理画面が一時的に外れる。
			// 新しい着信はCanShareで拒否し、進行中のログインは維持する。
			if err != nil && !errors.Is(err, errSwitching) {
				return err
			}
		}
	}
}
