//go:build freerdp && cgo

package viewer

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/pion/webrtc/v4"
)

var errLoginComplete = errors.New("物理コンソールのサインインが完了しました")

type loginControls struct {
	next     <-chan struct{}
	commands <-chan signininput.Action
	draw     func([]byte)
}

type loginViewer struct {
	loginControls
	link   *peer.Link
	stream *peer.Stream
}

func readConsoleLogin(ctx context.Context, link *peer.Link, controls loginControls) (result error) {
	stop := context.AfterFunc(ctx, link.Close)
	defer stop()

	stream, track, err := openLoginViewer(ctx, link)
	if err != nil {
		return err
	}

	viewer := loginViewer{loginControls: controls, link: link, stream: stream}
	notice, inputDone := viewer.watch(ctx)
	defer func() {
		link.Close()
		<-inputDone

		if <-notice == nil && link.Recheck(ctx) == nil {
			result = errLoginComplete
		}
	}()

	return viewer.readFrames(ctx, track)
}

func openLoginViewer(ctx context.Context, link *peer.Link) (*peer.Stream, *webrtc.TrackRemote, error) {
	const startupTimeout = 15 * time.Second
	start, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()

	stream, err := link.Open(start, authentication.PhysicalSignIn)
	if err != nil {
		return nil, nil, err
	}

	track, err := stream.ConsoleLoginTrack(start)
	if err != nil {
		return nil, nil, err
	}

	return stream, track, nil
}

func (viewer loginViewer) watch(ctx context.Context) (<-chan error, <-chan struct{}) {
	notice := make(chan error, 1)
	inputDone := make(chan struct{})
	go func() {
		defer close(inputDone)
		viewer.sendInput(ctx)
	}()
	go func() {
		err := viewer.stream.AwaitConsoleLogin(ctx)
		notice <- err

		if err != nil {
			viewer.link.Close()
		}
	}()

	return notice, inputDone
}

func (viewer loginViewer) readFrames(ctx context.Context, track *webrtc.TrackRemote) error {
	builder := newBuilder(track.SSRC())

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-viewer.link.Done():
			return peer.ErrClosed
		case <-viewer.next:
		}

		frame, err := readLoginFrame(track, builder)
		if err != nil {
			return err
		}

		if err := viewer.link.Recheck(ctx); err != nil {
			return err
		}

		viewer.draw(frame)
	}
}

func readLoginFrame(track *webrtc.TrackRemote, builder *assembler) ([]byte, error) {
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

func (viewer loginViewer) sendInput(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-viewer.link.Done():
			return
		case action, ok := <-viewer.commands:
			if !ok {
				return
			}

			if err := viewer.stream.SendLoginAction(ctx, action); err != nil {
				if !errors.Is(err, peer.ErrClosed) {
					viewer.link.Close()
				}

				return
			}
		}
	}
}
