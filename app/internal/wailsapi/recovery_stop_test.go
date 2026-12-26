package wailsapi

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

func pendingRecovery(t *testing.T, purpose authentication.Purpose) (peer.Recovery, string) {
	t.Helper()
	host, _ := checkedHost(t)
	marker := filepath.Join(t.TempDir(), "receiving-stopped")
	host.ownership.marker = marker

	setup, key, err := host.claimIncoming(t.Context(), sampleNonce, purpose)
	clear(key)

	if err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(t.Context(), setup.Target); err != nil || !ok {
		t.Fatal("停止前に許可を確認できません", err)
	}

	return setup, marker
}

func TestRDPStopped(t *testing.T) {
	setup, marker := pendingRecovery(t, authentication.RDP)
	if err := os.WriteFile(marker, nil, privateFile); err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(t.Context(), setup.Target); err != nil || ok {
		t.Fatal("受信停止後もRDPの復旧許可が有効です", err)
	}
}

func TestVNCStopped(t *testing.T) {
	setup, marker := pendingRecovery(t, authentication.VNC)
	if err := os.WriteFile(marker, nil, privateFile); err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(t.Context(), setup.Target); err != nil || ok {
		t.Fatal("受信停止後もVNCの復旧許可が有効です", err)
	}
}

func TestRecoveryMissingDirectory(t *testing.T) {
	setup, marker := pendingRecovery(t, authentication.VNC)
	if err := os.Remove(filepath.Dir(marker)); err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(t.Context(), setup.Target); err != nil || ok {
		t.Fatal("停止設定を確認できない状態で復旧を許可しました", err)
	}
}

func TestRecoveryDetached(t *testing.T) {
	host, _ := checkedHost(t)
	current := true
	host.ownership.current = func() bool { return current }

	setup, key, err := host.claimIncoming(t.Context(), sampleNonce, authentication.VNC)
	clear(key)

	if err != nil {
		t.Fatal(err)
	}

	if ok, err := setup.Allowed(t.Context(), setup.Target); err != nil || !ok {
		t.Fatal("照合済みの端末を確認できません", err)
	}

	current = false

	if ok, err := setup.Allowed(t.Context(), setup.Target); err != nil || ok {
		t.Fatal("登録DBを失った後も復旧中の許可が残りました", err)
	}
}
