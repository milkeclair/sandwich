package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/portal"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func screenHost(t *testing.T) (*Devices, request, portal.Selection) {
	t.Helper()

	host, req := approvedHost(t)
	if !host.StartHost(req.Exchange.Local) {
		t.Fatal("開始できない")
	}

	selection, err := host.Restore(t.Context(), req.Exchange.Local)
	if err != nil || selection.Save == nil {
		t.Fatal("保存できない", err)
	}

	return host, req, selection
}

func TestManualScreen(t *testing.T) {
	host, req := pendingHost(hostSetup{test: t, automatic: false})
	if !consent(t, host, req) || !host.StartHost(req.Exchange.Local) {
		t.Fatal("手動許可できない")
	}

	selection, err := host.Restore(t.Context(), req.Exchange.Local)
	if err != nil || selection.Save != nil || selection.Token != "" {
		t.Fatal("手動許可で復元した", err)
	}
}

func TestScreenRestore(t *testing.T) {
	host, req, selection := screenHost(t)
	if err := selection.Save(t.Context(), "grant"); err != nil {
		t.Fatal(err)
	}

	restored, err := host.Restore(t.Context(), req.Exchange.Local)
	if err != nil || restored.Token != "grant" {
		t.Fatal("復元できない", err)
	}
}

func TestScreenOrigin(t *testing.T) {
	host, req, selection := screenHost(t)
	if err := selection.Save(t.Context(), "grant"); err != nil {
		t.Fatal(err)
	}

	host.profile.origin = "https://other.example.org/"
	if _, err := host.Restore(t.Context(), req.Exchange.Local); err == nil {
		t.Fatal("別の接続先に復元できた")
	}
}

func TestScreenRevoked(t *testing.T) {
	host, req, selection := screenHost(t)
	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if err := selection.Save(t.Context(), "grant"); err == nil {
		t.Fatal("許可解除後に保存した")
	}
}

func TestScreenCancelled(t *testing.T) {
	host, _, selection := screenHost(t)
	host.connection.comparison = comparison{}

	if err := selection.Save(t.Context(), "grant"); err == nil {
		t.Fatal("要求の終了後に保存した")
	}
}
