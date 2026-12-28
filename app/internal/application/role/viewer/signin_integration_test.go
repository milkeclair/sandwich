//go:build integration && freerdp && cgo && (windows || linux || (darwin && !ios))

package viewer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"errors"
	"image"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/signininput"
	"github.com/milkeclair/sandwich/app/internal/media/vp9"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/pion/webrtc/v4"
)

type loginTestIdentity struct {
	key    ed25519.PrivateKey
	device pairing.Device
	nonce  string
}

func signInIdentity(t *testing.T, salt string) loginTestIdentity {
	t.Helper()

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := authentication.Identity(key)
	device.Binding = strings.Repeat(salt, 64)

	return loginTestIdentity{key: key, device: device, nonce: strings.Repeat(salt, 36)}
}

type loginIdentities struct{ self, target loginTestIdentity }

type loginFixture struct {
	t   *testing.T
	ctx context.Context
}

func (fixture loginFixture) openLink(ids loginIdentities) *peer.Link {
	t, ctx := fixture.t, fixture.ctx
	self, target := ids.self, ids.target
	t.Helper()

	setup := peer.Recovery{Purpose: authentication.PhysicalSignIn, Origin: "https://example.org"}
	setup.Self, setup.Target = self.device, target.device
	setup.Local, setup.Remote = self.nonce, target.nonce
	setup.Allowed = func(_ context.Context, candidate pairing.Device) (bool, error) {
		return candidate == target.device, nil
	}

	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetIPFilter(net.IP.IsLoopback)

	link, err := peer.NewRoutedLink(ctx, peer.LinkRoute{Recovery: setup, Settings: settings})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(link.Close)

	return link
}

type loginPair struct {
	host, viewer *peer.Link
	viewerID     loginTestIdentity
}

func negotiateSignIn(t *testing.T, ctx context.Context) loginPair {
	t.Helper()
	hostID, viewerID := signInIdentity(t, "a"), signInIdentity(t, "b")
	fixture := loginFixture{t: t, ctx: ctx}
	host := fixture.openLink(loginIdentities{self: hostID, target: viewerID})
	viewer := fixture.openLink(loginIdentities{self: viewerID, target: hostID})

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

	return loginPair{host: host, viewer: viewer, viewerID: viewerID}
}

func TestLoginHandoff(t *testing.T) {
	const timeout = 8 * time.Second
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()

	pair := negotiateSignIn(t, ctx)
	frames := make(chan []byte, 1)
	result := make(chan error, 1)
	next := make(chan struct{}, 1)
	next <- struct{}{}
	go func() {
		result <- readConsoleLogin(ctx, pair.viewer, loginControls{next: next, draw: func(frame []byte) {
			frames <- append([]byte(nil), frame...)
		}})
	}()

	fixture := loginFixture{t: t, ctx: ctx}
	fixture.complete(pair.host, frames)

	select {
	case err := <-result:
		if !errors.Is(err, errLoginComplete) {
			t.Fatalf("viewer did not recognize confirmed sign-in: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("viewer did not finish while waiting for another frame")
	}

	target, matched := pair.viewer.ConsoleLoginTarget(pair.viewerID.nonce)
	if !target.Confirmed || !matched {
		t.Fatal("viewer did not record the authenticated handoff")
	}
}

func (fixture loginFixture) complete(host *peer.Link, frames <-chan []byte) {
	t, ctx := fixture.t, fixture.ctx
	t.Helper()

	stream, err := host.Open(ctx, authentication.PhysicalSignIn)
	if err != nil {
		t.Fatal(err)
	}

	fixture.sendFrame(stream, frames)
	inputDone := make(chan error, 1)
	go func() {
		inputDone <- stream.ReceiveLoginInput(ctx, func(signininput.Action) error {
			return errors.New("unexpected action")
		})
	}()

	if err := stream.NotifyConsoleLogin(ctx); err != nil {
		t.Fatal(err)
	}

	if err := <-inputDone; err != nil {
		t.Fatal(err)
	}

	host.Close()
}

func (fixture loginFixture) sendFrame(stream *peer.Stream, frames <-chan []byte) {
	t, ctx := fixture.t, fixture.ctx
	t.Helper()
	var encoder vp9.Encoder
	defer encoder.Close()
	const size, fps = 64, 10
	encoded := encoder.Encode(image.NewRGBA(image.Rect(0, 0, size, size)), fps)

	if err := stream.SendLoginFrame(ctx, encoded, time.Second/fps); err != nil {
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
