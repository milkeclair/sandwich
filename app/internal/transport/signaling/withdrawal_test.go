package signaling

import (
	"context"
	"crypto/ed25519"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/db"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

func TestWithdrawalWithoutLease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registration.db")
	link, target := registeredLink(t, path)

	flow := hostFlow(t)
	if !flow.Send(vncOffer) || !flow.Receive([]byte(`{"type":"answer"}`)) {
		t.Fatal("応答を確認できません")
	}

	socket := recoverySocket(t, func(conn *websocket.Conn) { _, _, _ = conn.Read(t.Context()) })

	admin, err := db.OpenExisting(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = admin.Close() }()
	control := pairing.Store{DB: admin}

	recovery := Recovery{Serve: func(run context.Context, _ *peer.Link) {
		if err := control.SetRecovery(run, pairing.Grants{Sealed: nil, Previous: []pairing.Device{target}, Selected: nil}); err != nil {
			t.Error(err)

			return
		}

		<-run.Done()
	}}

	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()

	if reason := recovery.serve(ctx, link, leaseStream{socket: socket, flow: flow}); reason != "approval_required" || ctx.Err() != nil {
		t.Fatal("仲介先の通知がない間に復旧許可を取り消しても中継が止まりません", reason, ctx.Err())
	}
}

func registeredLink(t *testing.T, path string) (*peer.Link, pairing.Device) {
	t.Helper()
	ctx := t.Context()
	store := registrationStore(t, path)
	local := freshDevice(t)
	target := freshDevice(t)

	target.Binding = strings.Repeat("c", 64)
	if err := store.Register(ctx, target); err != nil {
		t.Fatal(err)
	}

	if err := store.SetApproval(ctx, pairing.Approval{Device: target, Automatic: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetReceiver(ctx, pairing.Reception{Sealed: nil, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	if err := store.SetRecovery(ctx, pairing.Grants{Sealed: nil, Previous: nil, Selected: []pairing.Device{target}}); err != nil {
		t.Fatal(err)
	}

	link, err := peer.NewLink(ctx, peer.Recovery{
		Purpose: authentication.VNC, Origin: "https://example.org/", Local: strings.Repeat("a", 36), Remote: strings.Repeat("b", 36),
		Self: local, Target: target,
		Allowed: func(run context.Context, device pairing.Device) (bool, error) {
			return store.Recovery(run, nil, device)
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(link.Close)

	return link, target
}

func TestRecoveryStillAllowed(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	started := make(chan struct{})
	checked := make(chan struct{}, 1)
	link := checkedLink(t, func(context.Context, pairing.Device) (bool, error) {
		select {
		case <-started:
			select {
			case checked <- struct{}{}:
			default:
			}
		default:
		}

		return true, nil
	})

	flow := hostFlow(t)
	if !flow.Send(recoveryOffer) || !flow.Receive([]byte(`{"type":"answer"}`)) {
		t.Fatal("応答を確認できません")
	}

	socket := recoverySocket(t, func(conn *websocket.Conn) {
		select {
		case <-checked:
			_ = conn.Close(websocket.StatusNormalClosure, "ended")
		case <-ctx.Done():
		}
	})

	recovery := Recovery{Serve: func(run context.Context, _ *peer.Link) {
		close(started)
		<-run.Done()
	}}
	if reason := recovery.serve(ctx, link, leaseStream{socket: socket, flow: flow}); reason != "ended" {
		t.Fatal("許可が有効な間に仲介先の終了を待てません", reason)
	}
}

func freshDevice(t *testing.T) pairing.Device {
	t.Helper()

	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	return pairing.FromKey(public)
}

func registrationStore(t *testing.T, path string) pairing.Store {
	t.Helper()
	ctx := t.Context()

	conn, err := db.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })
	store := pairing.Store{DB: conn}

	return store
}
