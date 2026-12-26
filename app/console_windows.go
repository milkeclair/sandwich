//go:build windows

package main

import (
	"context"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func prepareConsole(origin string) func(context.Context) error {
	if !wailsapi.RecoveryActive(origin) {
		return nil
	}

	session, err := rdphost.PrepareHandoff()
	if err != nil {
		return nil
	}

	return session.Move
}
