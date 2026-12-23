//go:build linux && !android && cgo && integration

package wailsapi

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestPausedStandby(t *testing.T) {
	origin, _ := testRegistration(t)
	owner := NewDevices(origin)
	defer owner.Close()

	if err := owner.open(); err != nil {
		t.Fatal(err)
	}

	grantViewer(t, owner)

	marker := filepath.Join(t.TempDir(), "receiving-stopped")

	service, err := OpenStandby(t.Context(), origin, marker)
	if err != nil {
		t.Fatal(err)
	}
	defer service.Close()

	receiver, err := service.Standby(t.Context())
	if err != nil || receiver == nil {
		t.Fatal("復旧受付を開始できません", err)
	}

	if err := os.WriteFile(marker, nil, privateFile); err != nil {
		t.Fatal(err)
	}

	if _, err := receiver.Sign(t.Context(), sampleNonce); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("停止を保存した後も復旧受付に署名しました", err)
	}
}
