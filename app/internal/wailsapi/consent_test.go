package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func approvedHost(t *testing.T) (*Devices, request) {
	t.Helper()

	return pendingHost(hostSetup{test: t, automatic: true})
}

func TestPendingStart(t *testing.T) {
	host, req := beforeCheck(hostSetup{test: t, automatic: true})
	if host.StartHost(req.Exchange.Local) {
		t.Fatal("承認前に開始した")
	}
}

func TestOtherStart(t *testing.T) {
	host, _ := approvedHost(t)
	if host.StartHost("12345678-1234-4234-8234-123456789099") {
		t.Fatal("別の要求を開始した")
	}
}

func TestSingleStart(t *testing.T) {
	host, req := approvedHost(t)
	if !host.StartHost(req.Exchange.Local) {
		t.Fatal("承認された要求を開始できない")
	}

	if host.StartHost(req.Exchange.Local) {
		t.Fatal("同じ要求を再利用した")
	}
}

func TestCancelledStart(t *testing.T) {
	host, req := approvedHost(t)

	req.Action = "discard"
	if err := host.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	if host.StartHost(req.Exchange.Local) {
		t.Fatal("取り消した要求を開始した")
	}
}

func TestRemovedStart(t *testing.T) {
	host, req := approvedHost(t)
	if err := host.profile.store.Revoke(t.Context(), req.Device); err != nil {
		t.Fatal(err)
	}

	if host.StartHost(req.Exchange.Local) {
		t.Fatal("登録を削除した後で開始した")
	}
}

func TestWithdrawnStart(t *testing.T) {
	host, req := approvedHost(t)
	if err := host.profile.store.SetApproval(t.Context(), pairing.Approval{Device: req.Device, Automatic: false}); err != nil {
		t.Fatal(err)
	}

	if host.StartHost(req.Exchange.Local) {
		t.Fatal("自動許可を取り消した後で開始した")
	}
}

func TestViewerStart(t *testing.T) {
	devices := Devices{connection: connection{comparison: comparison{side: participant{viewer: true, local: "viewer"}, consent: permission{allowed: true}}}}
	if devices.StartHost("viewer") {
		t.Fatal("操作側の照合結果で共有を開始した")
	}
}
