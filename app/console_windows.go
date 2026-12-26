//go:build windows

package main

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func prepareConsole(origin string) func(context.Context) error {
	const (
		startupLimit = 8 * time.Second
		interval     = 200 * time.Millisecond
	)

	deadline := time.Now().Add(startupLimit)
	// ログオンタスクは、RDP セッションが操作可能になる直前に起動することがある。
	for wailsapi.RecoveryActive(origin) {
		if session, err := rdphost.PrepareHandoff(); err == nil {
			return session.Move
		}

		if time.Now().After(deadline) {
			break
		}

		time.Sleep(interval)
	}

	return nil
}
