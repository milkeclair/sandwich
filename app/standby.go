package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/milkeclair/sandwich/app/internal/application/receiver/standby"
	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

type startup struct {
	args []string
	file string
}

func runStandby(start startup, run func(context.Context, string, string) error) error {
	args, file := start.args, start.file
	if len(args) != 2 || args[1] != "--standby" || !filepath.IsAbs(file) || os.Getenv("SANDWICH_RESTART") == "1" {
		return os.ErrInvalid
	}

	// 画面のない起動では配布時の既定値で設定を作らず、登録済みの仲介先だけを使う。
	origin := configured(file, "")
	if origin == "" {
		return os.ErrInvalid
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	err := run(ctx, file, origin)
	if errors.Is(err, rdphost.ErrSignedIn) {
		return nil
	}

	return err
}

func launchSeat(args []string) bool {
	switch {
	case slices.Contains(args, "--check-seat"):
		if err := seatCommand(args, "--check-seat", standby.CheckSeat); err != nil {
			log.Fatal("ログイン画面と登録サービスの対応を確認できませんでした。")
		}
	case slices.Contains(args, "--recovery-seat"):
		if err := seatCommand(args, "--recovery-seat", standby.RunSeat); err != nil {
			log.Fatal("ログイン画面の復旧を準備または継続できませんでした。")
		}
	default:
		return false
	}

	return true
}

func seatCommand(args []string, flag string, run func(context.Context, []string) error) error {
	if len(args) < 3 || args[1] != flag {
		return os.ErrInvalid
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	return run(ctx, args[2:])
}
