package viewer

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

var errPhysicalSignInComplete = errors.New("物理コンソールのサインインが完了しました")

func readPhysicalSignIn(ctx context.Context, link *peer.Link, next <-chan struct{}, commands <-chan signininput.Action, draw func([]byte)) (result error) {
	stop := context.AfterFunc(ctx, link.Close)
	defer stop()
	start, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	stream, err := link.Open(start, authentication.PhysicalSignIn)
	if err != nil {
		return err
	}

	track, err := stream.PhysicalSignInTrack(start)
	if err != nil {
		return err
	}

	cancel()

	notice := make(chan error, 1)
	inputDone := make(chan struct{})
	go func() {
		defer close(inputDone)
		sendPhysicalSignInInput(ctx, link, stream, commands)
	}()
	go func() {
		err := stream.WaitPhysicalSignInComplete(ctx)
		notice <- err

		if err != nil {
			link.Close()
		}
	}()
	defer func() {
		link.Close()
		<-inputDone

		if <-notice == nil && link.Recheck(ctx) == nil {
			result = errPhysicalSignInComplete
		}
	}()

	builder := newBuilder(track.SSRC())

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-link.Done():
			return peer.ErrClosed
		case <-next:
		}

		sample := builder.Pop()
		for sample == nil {
			packet, _, err := track.ReadRTP()
			if err != nil {
				return err
			}

			builder.Push(packet)
			sample = builder.Pop()
		}

		if len(sample.Data) == 0 || len(sample.Data) > maxFrame {
			return os.ErrInvalid
		}

		if err := link.Recheck(ctx); err != nil {
			return err
		}

		draw(sample.Data)
	}
}

func sendPhysicalSignInInput(ctx context.Context, link *peer.Link, stream *peer.Stream, commands <-chan signininput.Action) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-link.Done():
			return
		case action, ok := <-commands:
			if !ok {
				return
			}

			if err := stream.SendPhysicalSignInAction(ctx, action); err != nil {
				if !errors.Is(err, peer.ErrClosed) {
					link.Close()
				}

				return
			}
		}
	}
}
