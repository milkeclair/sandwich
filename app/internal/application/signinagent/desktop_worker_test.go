//go:build windows && amd64

package signinagent

import (
	"context"
	"errors"
	"image"
	"net"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
)

func TestWorkerStop(t *testing.T) {
	const stopFromVideo, stopFromInput = true, false
	t.Run("video", func(t *testing.T) { checkWorkerStop(t, stopFromVideo) })
	t.Run("input", func(t *testing.T) { checkWorkerStop(t, stopFromInput) })
}

func checkWorkerStop(t *testing.T, stopInVideo bool) {
	t.Helper()

	const timeout = time.Second
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()

	worker, service := net.Pipe()
	defer func() { _ = service.Close() }()

	if err := service.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		t.Fatal(err)
	}

	video, input := workerStopCallbacks(worker, stopInVideo)
	done := make(chan error, 1)
	go func() { done <- runDesktopWorker(ctx, worker, desktopTasks{video: video, input: input}) }()

	var frame image.RGBA
	if _, err := capture.ReadLocalFrame(service, &frame); !errors.Is(err, capture.ErrLocalStop) {
		t.Fatalf("stop record not received: %v", err)
	}

	select {
	case err := <-done:
		if !errors.Is(err, capture.ErrLocalStop) {
			t.Fatalf("wrong local stop result: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("worker did not release the local input and capture pipe")
	}
}

func workerStopCallbacks(worker net.Conn, stopInVideo bool) (video, input func(context.Context) error) {
	video = func(ctx context.Context) error {
		if stopInVideo {
			return capture.ErrLocalStop
		}

		<-ctx.Done()

		return ctx.Err()
	}
	input = func(ctx context.Context) error {
		if !stopInVideo {
			return capture.ErrLocalStop
		}

		var input [1]byte
		_, err := worker.Read(input[:])

		return err
	}

	return video, input
}
