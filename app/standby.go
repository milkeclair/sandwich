package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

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

func seatCommand(args []string, flag string, run func(context.Context, []string) error) error {
	if len(args) < 3 || args[1] != flag {
		return os.ErrInvalid
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	return run(ctx, args[2:])
}
