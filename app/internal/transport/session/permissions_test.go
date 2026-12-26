package session

import "testing"

const permissionMessage = `{"type":"permissions"}`

func TestEarlyPermissions(t *testing.T) {
	if requested(t).Send(permissionMessage) {
		t.Fatal("照合前に期限を延長した")
	}
}

func TestPermissionOffer(t *testing.T) {
	host := requested(t)
	exchangeKeys(t, peers{host: host, viewer: introducedViewer(t)})

	if !host.Send(permissionMessage) || !host.Send(`{"type":"offer"}`) {
		t.Fatal("OSの確認後に交渉できない")
	}
}

func TestRepeatPermissions(t *testing.T) {
	host := requested(t)
	exchangeKeys(t, peers{host: host, viewer: introducedViewer(t)})

	if !host.Send(permissionMessage) || host.Send(permissionMessage) {
		t.Fatal("許可待ちを一度に限定できない")
	}
}
