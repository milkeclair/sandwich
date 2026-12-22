//go:build cgo && (windows || (linux && !android && integration))

package wailsapi

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

func TestProcessResume(t *testing.T) {
	const server = "SANDWICH_TEST_ORIGIN"
	const public = "SANDWICH_TEST_PUBLIC"
	if origin := os.Getenv(server); origin != "" {
		verifyResume(t, origin, os.Getenv(public))
		return
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	origin := "https://" + rand.Text() + ".example/"
	devices := NewDevices(origin)
	defer devices.Close()
	if err := devices.open(); err != nil {
		t.Fatal(err)
	}
	if err := devices.rotate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := devices.store.SetReceiver(t.Context(), devices.sealed, true); err != nil {
		t.Fatal(err)
	}
	key := authentication.Identity(devices.key).Key
	devices.Close()

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestProcessResume$")
	// 子プロセスには照合用の公開鍵だけを渡し、秘密鍵はOSの保管先から復元させる。
	cmd.Env = append(os.Environ(), server+"="+origin, public+"="+key)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("別プロセスで受信登録を復元できない: %v %s", err, out)
	}
}

func verifyResume(t *testing.T, origin, expected string) {
	t.Helper()
	devices := NewDevices(origin)
	defer devices.Close()
	receiver, err := devices.Receiver(t.Context())
	if err != nil || receiver == nil {
		t.Fatal("受信登録を読み取れない", err)
	}
	key, err := receiver.Device.PublicKey()
	if err != nil || receiver.Device.Key != expected {
		t.Fatal("登録時と異なる端末鍵を使用した")
	}
	sig, err := receiver.Sign(t.Context(), sampleNonce)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(sig)
	input := "sandwich/resume/v1/" + origin + receiver.Device.ID + "/" + sampleNonce
	if err != nil || !ed25519.Verify(key, []byte(input), raw) {
		t.Fatal("復元した受信端末の署名を検証できない")
	}
}
