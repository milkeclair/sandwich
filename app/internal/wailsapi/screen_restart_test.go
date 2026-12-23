package wailsapi

import (
	"crypto/ed25519"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/portal"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

const nextNonce = "12345678-1234-4234-9234-123456789014"

func trustedViewer(t *testing.T, store pairing.Store) ed25519.PrivateKey {
	t.Helper()

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	device := authentication.Identity(key)

	device.Binding = testBinding
	if err := store.Register(t.Context(), device); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(t.Context(), pairing.Approval{Device: device, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	return key
}

type screenRequest struct {
	host   *Devices
	viewer ed25519.PrivateKey
	local  string
}

func selectScreen(t *testing.T, screen screenRequest) portal.Selection {
	t.Helper()
	host, viewer, local := screen.host, screen.viewer, screen.local
	ctx := t.Context()

	received := incomingWith(ctx, invitationCase{test: t, host: host, viewer: viewer, local: local, known: true, inspect: host.Inspect})

	req, decision := received.req, received.decision
	if !decision.Automatic {
		t.Fatal("自動許可の対象外")
	}

	_, ready, err := host.Inspect(ctx, local, signaling.Incoming{Type: "checked", Proof: req.Exchange.Proof})
	if err != nil || !ready.Ready || !host.StartHost(local) {
		t.Fatal("共有要求を開始できない", err)
	}

	selection, err := host.Restore(ctx, local)
	if err != nil || selection.Save == nil {
		t.Fatal("画面を選択できない", err)
	}

	return selection
}

func TestScreenRestart(t *testing.T) {
	dir := t.TempDir()

	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	first := openIdentity(t, identitySource{dir: dir, root: root})

	first.profile.origin = "https://example.org/"
	if err := first.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}

	viewer := trustedViewer(t, first.profile.store)

	selection := selectScreen(t, screenRequest{host: first, viewer: viewer, local: sampleNonce})
	if err := selection.Save(t.Context(), "grant"); err != nil {
		t.Fatal(err)
	}

	first.Close()

	next := openIdentity(t, identitySource{dir: dir, root: root})

	next.profile.origin = first.profile.origin
	if selectScreen(t, screenRequest{host: next, viewer: viewer, local: nextNonce}).Token != "grant" {
		t.Fatal("再起動後に同じ登録の画面選択を失った")
	}
}

func TestSeparateViewers(t *testing.T) {
	dir := t.TempDir()

	_, root, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	first := openIdentity(t, identitySource{dir: dir, root: root})
	first.profile.origin = "https://example.org/"
	viewer := trustedViewer(t, first.profile.store)
	other := trustedViewer(t, first.profile.store)

	selection := selectScreen(t, screenRequest{host: first, viewer: viewer, local: sampleNonce})
	if err := selection.Save(t.Context(), "grant"); err != nil {
		t.Fatal(err)
	}

	first.Close()

	next := openIdentity(t, identitySource{dir: dir, root: root})

	next.profile.origin = first.profile.origin
	if selectScreen(t, screenRequest{host: next, viewer: other, local: nextNonce}).Token != "" {
		t.Fatal("別の自動許可端末が画面選択を引き継いだ")
	}
}
