//go:build integration && cgo && (windows || linux || (darwin && !ios))

package viewer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/media/vp9"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

type signInTestIdentity struct {
	key    ed25519.PrivateKey
	device pairing.Device
	nonce  string
}

func signInIdentity(t *testing.T, salt string) signInTestIdentity {
	t.Helper()

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := authentication.Identity(key)
	device.Binding = strings.Repeat(salt, 64)

	return signInTestIdentity{key: key, device: device, nonce: strings.Repeat(salt, 36)}
}

func newSignInTestLink(t *testing.T, ctx context.Context, self, target signInTestIdentity) *peer.Link {
	t.Helper()

	setup := peer.Recovery{Purpose: authentication.PhysicalSignIn, Origin: "https://example.org"}
	setup.Self, setup.Target = self.device, target.device
	setup.Local, setup.Remote = self.nonce, target.nonce
	setup.Allowed = func(_ context.Context, candidate pairing.Device) (bool, error) {
		return candidate == target.device, nil
	}

	link, err := peer.NewLoopbackLink(ctx, setup)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(link.Close)

	return link
}

func negotiateSignIn(t *testing.T, ctx context.Context) (*peer.Link, *peer.Link, signInTestIdentity) {
	t.Helper()
	hostID, viewerID := signInIdentity(t, "a"), signInIdentity(t, "b")
	host, viewer := newSignInTestLink(t, ctx, hostID, viewerID), newSignInTestLink(t, ctx, viewerID, hostID)

	offer, err := host.Offer(ctx, hostID.key)
	if err != nil {
		t.Fatal(err)
	}

	answer, err := viewer.Answer(ctx, viewerID.key, offer)
	if err != nil {
		t.Fatal(err)
	}

	if err := host.Accept(ctx, answer); err != nil {
		t.Fatal(err)
	}

	return host, viewer, viewerID
}

func TestPhysicalSignInViewerHandsOffWithoutAnotherFrameRequest(t *testing.T) {
	const timeout = 8 * time.Second
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()

	host, viewer, viewerID := negotiateSignIn(t, ctx)
	frames := make(chan []byte, 1)
	result := make(chan error, 1)
	next := make(chan struct{}, 1)
	next <- struct{}{}
	go func() {
		result <- readPhysicalSignIn(ctx, viewer, next, nil, func(frame []byte) {
			frames <- append([]byte(nil), frame...)
		})
	}()

	completeSignInTest(t, ctx, host, frames)

	select {
	case err := <-result:
		if !errors.Is(err, errPhysicalSignInComplete) {
			t.Fatalf("viewer did not recognize confirmed sign-in: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("viewer did not finish while waiting for another frame")
	}

	_, confirmed, matched := viewer.PhysicalSignInTarget(viewerID.nonce)
	if !confirmed || !matched {
		t.Fatal("viewer did not record the authenticated handoff")
	}
}

func completeSignInTest(t *testing.T, ctx context.Context, host *peer.Link, frames <-chan []byte) {
	t.Helper()

	stream, err := host.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}

	sendSignInTestFrame(t, ctx, stream, frames)
	inputDone := make(chan error, 1)
	go func() {
		inputDone <- stream.ReceivePhysicalSignInInput(ctx, func(signininput.Action) error {
			return errors.New("unexpected action")
		})
	}()

	if err := stream.NotifyPhysicalSignInComplete(ctx); err != nil {
		t.Fatal(err)
	}

	if err := <-inputDone; err != nil {
		t.Fatal(err)
	}

	host.Close()
}

func sendSignInTestFrame(t *testing.T, ctx context.Context, stream *peer.Stream, frames <-chan []byte) {
	t.Helper()
	var encoder vp9.Encoder
	defer encoder.Close()
	const size, fps = 64, 10
	encoded := encoder.Encode(image.NewRGBA(image.Rect(0, 0, size, size)), fps)

	if err := stream.SendPhysicalSignInFrame(ctx, encoded, time.Second/fps); err != nil {
		t.Fatal(err)
	}

	select {
	case frame := <-frames:
		if !bytes.Equal(frame, encoded) {
			t.Fatal("viewer received the wrong frame")
		}
	case <-ctx.Done():
		t.Fatal("viewer did not display the sign-in frame")
	}
}
