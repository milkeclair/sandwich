//go:build windows && amd64 && cgo

package recovery

import (
	"context"
	"errors"
	"io"
	"os"
	"time"
)

func awaitConsoleLogon(ctx context.Context, captureErr error, inspect func() (same, unlocked bool)) bool {
	if !errors.Is(captureErr, io.EOF) && !errors.Is(captureErr, io.ErrUnexpectedEOF) &&
		!errors.Is(captureErr, os.ErrClosed) && !errors.Is(captureErr, os.ErrPermission) {
		return false
	}

	const readinessTimeout = 5 * time.Second
	wait, cancel := context.WithTimeout(ctx, readinessTimeout)
	defer cancel()

	const interval = 50 * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for wait.Err() == nil {
		same, unlocked := inspect()
		if !same {
			return false
		}

		if unlocked {
			return wait.Err() == nil
		}

		select {
		case <-wait.Done():
			return false
		case <-ticker.C:
		}
	}

	return false
}
