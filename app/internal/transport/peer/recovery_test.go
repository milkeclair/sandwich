package peer

import (
	"context"
	"crypto/ed25519"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/pion/webrtc/v4"
)

type endpoint struct {
	key   ed25519.PrivateKey
	setup Recovery
	store pairing.Store
}

func device(t *testing.T, nonce string) endpoint {
	t.Helper()

	conn, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	self := authentication.Identity(key)
	self.Binding = strings.Repeat(nonce, 64)

	return endpoint{key: key, store: pairing.Store{DB: conn}, setup: Recovery{
		Purpose: authentication.RDP, Origin: "https://example.org", Self: self, Local: strings.Repeat(nonce, 36),
	}}
}

func devices(t *testing.T) (endpoint, endpoint) {
	t.Helper()
	host, viewer := device(t, "a"), device(t, "b")
	host.setup.Target, host.setup.Remote, host.setup.Allowed = viewer.setup.Self, viewer.setup.Local, host.store.Automatic

	viewer.setup.Target, viewer.setup.Remote, viewer.setup.Allowed = host.setup.Self, host.setup.Local, viewer.store.Known
	if err := host.store.Register(t.Context(), host.setup.Target); err != nil {
		t.Fatal(err)
	}

	if err := viewer.store.Register(t.Context(), viewer.setup.Target); err != nil {
		t.Fatal(err)
	}

	if err := host.store.SetApproval(t.Context(), pairing.Approval{Device: host.setup.Target, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	return host, viewer
}

func (e endpoint) link(t *testing.T) *Link {
	t.Helper()
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetIPFilter(func(ip net.IP) bool { return ip.IsLoopback() })

	link, err := newLink(t.Context(), e.setup, settings, webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(link.Close)

	return link
}

func exchange(t *testing.T, host, viewer endpoint) (*Link, *Link) {
	t.Helper()
	first, second := host.link(t), viewer.link(t)

	offer, err := first.Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	answer, err := second.Answer(t.Context(), viewer.key, offer)
	if err != nil {
		t.Fatal(err)
	}

	if err := first.Accept(t.Context(), answer); err != nil {
		t.Fatal(err)
	}

	return first, second
}

const waitLimit = 8 * time.Second

func TestOtherPurpose(t *testing.T) {
	host, viewer := devices(t)
	viewer.setup.Purpose = authentication.VNC

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := viewer.link(t).Answer(t.Context(), viewer.key, offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestOtherSigner(t *testing.T) {
	host, viewer := devices(t)

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	offer.Signature, err = offer.Seal(authentication.Sender{Purpose: host.setup.Purpose, Origin: host.setup.Origin, Key: device(t, "c").key, Peer: viewer.setup.Self})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := viewer.link(t).Answer(t.Context(), viewer.key, offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestRevoked(t *testing.T) {
	host, viewer := devices(t)

	first, _ := exchange(t, host, viewer)
	if err := host.store.Revoke(t.Context(), host.setup.Target); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if _, err := first.Open(ctx, authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestManualApproval(t *testing.T) {
	host, _ := devices(t)
	if err := host.store.SetApproval(t.Context(), pairing.Approval{Device: host.setup.Target, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if _, err := NewLink(t.Context(), host.setup); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestBeforeAnswer(t *testing.T) {
	host, _ := devices(t)
	if _, err := host.link(t).Open(t.Context(), authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestChangedAnswer(t *testing.T) {
	host, viewer := devices(t)
	first, second := host.link(t), viewer.link(t)

	offer, err := first.Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	answer, err := second.Answer(t.Context(), viewer.key, offer)
	if err != nil {
		t.Fatal(err)
	}

	answer.SDP += "\r\n"
	if err := first.Accept(t.Context(), answer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestEarlierOffer(t *testing.T) {
	host, viewer := devices(t)

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	viewer.setup.Local = strings.Repeat("c", 36)
	if _, err := viewer.link(t).Answer(t.Context(), viewer.key, offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}
