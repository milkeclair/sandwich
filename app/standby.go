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

const (
	standbyFlag         = "--standby"
	physicalStandbyFlag = "--standby-physical-signin"
)

func launchStandby(start startup) bool {
	var run func(context.Context, string, string) error

	switch {
	case slices.Contains(start.args, physicalStandbyFlag):
		run = standby.RunPhysicalSignIn
	case slices.Contains(start.args, standbyFlag):
		run = standby.Run
	default:
		return false
	}

	if err := runStandby(start, run); err != nil {
		log.Fatal("復旧の受付を開始または継続できませんでした。")
	}

	return true
}

func runStandby(start startup, run func(context.Context, string, string) error) error {
	args, file := start.args, start.file
	if len(args) != 2 || (args[1] != standbyFlag && args[1] != physicalStandbyFlag) || !filepath.IsAbs(file) || os.Getenv("SANDWICH_RESTART") == "1" {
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
	var (
		flag, failure string
		run           func(context.Context, []string) error
	)

	switch {
	case slices.Contains(args, "--check-seat"):
		flag = "--check-seat"
		failure = "ログイン画面と登録サービスの対応を確認できませんでした。"
		run = standby.CheckSeat
	case slices.Contains(args, "--recovery-seat"):
		flag = "--recovery-seat"
		failure = "ログイン画面の復旧を準備または継続できませんでした。"
		run = standby.RunSeat
	default:
		return false
	}

	if len(args) < 3 || args[1] != flag {
		log.Fatal(failure)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := run(ctx, args[2:]); err != nil {
		log.Fatal(failure)
	}

	return true
}
