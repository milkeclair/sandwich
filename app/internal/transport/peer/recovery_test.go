package peer

import (
	"crypto/ed25519"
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

	link, err := newLink(t.Context(), e.setup, network{settings: settings})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(link.Close)

	return link
}

func (host endpoint) exchange(t *testing.T, viewer endpoint) (*Link, *Link) {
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
