package wailsapi

import "testing"

func TestAdministrativeViewerRequiresStartedSharing(t *testing.T) {
	host, req := approvedHost(t)

	local := req.Exchange.Local
	if !host.KnownAdministrativePeer(t.Context(), req.Device) {
		t.Fatal("登録済み端末を確認できなかった")
	}

	if _, ok := host.AdministrativeViewer(t.Context(), local); ok {
		t.Fatal("共有開始前の端末に管理操作を渡した")
	}

	if !host.StartHost(local) {
		t.Fatal("承認済み共有を開始できなかった")
	}

	device, ok := host.AdministrativeViewer(t.Context(), local)
	if !ok || device != req.Device {
		t.Fatal("共有中の登録端末を特定できなかった")
	}

	if _, ok := host.AdministrativeViewer(t.Context(), "other"); ok {
		t.Fatal("別の共有 ID に管理操作を渡した")
	}
}

func TestAdministrativeViewerRejectsChangedRegistration(t *testing.T) {
	host, req := approvedHost(t)

	local := req.Exchange.Local
	if !host.StartHost(local) {
		t.Fatal("承認済み共有を開始できなかった")
	}

	host.connection.comparison.side.device.Binding = "changed"
	if host.KnownAdministrativePeer(t.Context(), host.connection.comparison.side.device) {
		t.Fatal("登録が変わった端末を準備済みにできた")
	}

	if _, ok := host.AdministrativeViewer(t.Context(), local); ok {
		t.Fatal("登録が変わった端末へ管理操作を渡した")
	}
}
