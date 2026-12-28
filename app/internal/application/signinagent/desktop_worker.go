package signinagent

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

type desktopPort interface {
	io.Closer
	io.Writer
	SetWriteDeadline(time.Time) error
}

func runDesktopWorker(parent context.Context, pipe desktopPort, video, input func(context.Context) error) error {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)

	stop := context.AfterFunc(parent, func() { _ = pipe.Close() })
	defer stop()

	inputDone := make(chan error, 1)
	go func() {
		err := input(ctx)
		cancel(err)
		inputDone <- err
	}()

	videoErr := video(ctx)
	if parent.Err() == nil && (errors.Is(videoErr, capture.ErrLocalStop) || errors.Is(context.Cause(ctx), capture.ErrLocalStop)) {
		notifyLocalStop(pipe)
	}

	cancel(nil)
	_ = pipe.Close()
	inputErr := <-inputDone

	if parent.Err() != nil {
		return parent.Err()
	}

	if videoErr != nil && !errors.Is(videoErr, context.Canceled) {
		return videoErr
	}

	return inputErr
}

func notifyLocalStop(pipe desktopPort) {
	if err := pipe.SetWriteDeadline(time.Now().Add(time.Second)); err == nil {
		_ = capture.WriteLocalStop(pipe)
	}
}
