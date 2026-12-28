//go:build (freerdp || integration) && cgo

package viewer

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
	"github.com/pion/webrtc/v4"
)

var errPhysicalSignInComplete = errors.New("物理コンソールのサインインが完了しました")

func readPhysicalSignIn(ctx context.Context, link *peer.Link, next <-chan struct{}, commands <-chan signininput.Action, draw func([]byte)) (result error) {
	stop := context.AfterFunc(ctx, link.Close)
	defer stop()

	stream, track, err := openSignInViewer(ctx, link)
	if err != nil {
		return err
	}

	notice, inputDone := watchSignInViewer(ctx, link, stream, commands)
	defer func() {
		link.Close()
		<-inputDone

		if <-notice == nil && link.Recheck(ctx) == nil {
			result = errPhysicalSignInComplete
		}
	}()

	return readSignInFrames(ctx, link, next, track, draw)
}

func openSignInViewer(ctx context.Context, link *peer.Link) (*peer.Stream, *webrtc.TrackRemote, error) {
	const startupTimeout = 15 * time.Second
	start, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()

	stream, err := link.Open(start, authentication.PhysicalSignIn)
	if err != nil {
		return nil, nil, err
	}

	track, err := stream.PhysicalSignInTrack(start)
	if err != nil {
		return nil, nil, err
	}

	return stream, track, nil
}

func watchSignInViewer(ctx context.Context, link *peer.Link, stream *peer.Stream, commands <-chan signininput.Action) (<-chan error, <-chan struct{}) {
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

	return notice, inputDone
}

func readSignInFrames(ctx context.Context, link *peer.Link, next <-chan struct{}, track *webrtc.TrackRemote, draw func([]byte)) error {
	builder := newBuilder(track.SSRC())

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-link.Done():
			return peer.ErrClosed
		case <-next:
		}

		data, err := readSignInFrame(track, builder)
		if err != nil {
			return err
		}

		if err := link.Recheck(ctx); err != nil {
			return err
		}

		draw(data)
	}
}

func readSignInFrame(track *webrtc.TrackRemote, builder *assembler) ([]byte, error) {
	sample := builder.Pop()
	for sample == nil {
		packet, _, err := track.ReadRTP()
		if err != nil {
			return nil, err
		}

		builder.Push(packet)
		sample = builder.Pop()
	}

	if len(sample.Data) == 0 || len(sample.Data) > maxFrame {
		return nil, os.ErrInvalid
	}

	return sample.Data, nil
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
