package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/portal"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type screenFixture struct {
	host      *Devices
	req       request
	selection portal.Selection
}

func screenHost(t *testing.T) screenFixture {
	t.Helper()

	host, req := approvedHost(t)
	if !host.StartHost(req.Exchange.Local) {
		t.Fatal("開始できない")
	}

	selection, err := host.Restore(t.Context(), req.Exchange.Local)
	if err != nil || selection.Save == nil {
		t.Fatal("保存できない", err)
	}

	return screenFixture{host: host, req: req, selection: selection}
}

func TestManualScreen(t *testing.T) {
	host, req := pendingHost(hostSetup{test: t, automatic: false})
	if !host.consent(t, req) || !host.StartHost(req.Exchange.Local) {
		t.Fatal("手動許可できない")
	}

	selection, err := host.Restore(t.Context(), req.Exchange.Local)
	if err != nil || selection.Save != nil || selection.Token != "" {
		t.Fatal("手動許可で復元した", err)
	}
}

func TestScreenRestore(t *testing.T) {
	fixture := screenHost(t)

	host, req, selection := fixture.host, fixture.req, fixture.selection
	if err := selection.Save(t.Context(), "grant"); err != nil {
		t.Fatal(err)
	}

	restored, err := host.Restore(t.Context(), req.Exchange.Local)
	if err != nil || restored.Token != "grant" {
		t.Fatal("復元できない", err)
	}
}

func TestScreenOrigin(t *testing.T) {
	fixture := screenHost(t)

	host, req, selection := fixture.host, fixture.req, fixture.selection
	if err := selection.Save(t.Context(), "grant"); err != nil {
		t.Fatal(err)
	}

	host.profile.origin = "https://other.example.org/"
	if _, err := host.Restore(t.Context(), req.Exchange.Local); err == nil {
		t.Fatal("別の接続先に復元できた")
	}
}

func TestScreenRevoked(t *testing.T) {
	fixture := screenHost(t)

	host, req, selection := fixture.host, fixture.req, fixture.selection
	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if err := selection.Save(t.Context(), "grant"); err == nil {
		t.Fatal("許可解除後に保存した")
	}
}

func TestScreenCancelled(t *testing.T) {
	fixture := screenHost(t)
	host, selection := fixture.host, fixture.selection
	host.connection.comparison = comparison{}

	if err := selection.Save(t.Context(), "grant"); err == nil {
		t.Fatal("要求の終了後に保存した")
	}
}
