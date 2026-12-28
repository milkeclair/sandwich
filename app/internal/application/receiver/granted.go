package receiver

import (
	"context"
	"time"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func connectGranted(ctx context.Context, grant watchGrant) input.AdministrativeChannel {
	channel, err := consoleagent.ConnectAdministrative(ctx, grant.allowed)
	if err != nil {
		return nil
	}

	go watchAdministrative(ctx, grant)

	return channel
}

type watchGrant struct {
	allowed func() bool
	stop    context.CancelFunc
}

func watchAdministrative(ctx context.Context, grant watchGrant) {
	defer grant.stop()

	const retry = 250 * time.Millisecond
	ticker := time.NewTicker(retry)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !grant.allowed() {
				return
			}
		}
	}
}
