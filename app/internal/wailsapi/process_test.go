//go:build cgo && (windows || (linux && !android && integration))

package wailsapi

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestProcessResume(t *testing.T) {
	const server = "SANDWICH_TEST_ORIGIN"

	const public = "SANDWICH_TEST_PUBLIC"
	if origin := os.Getenv(server); origin != "" {
		verifyResume(t, resumeCheck{origin: origin, expected: os.Getenv(public)})

		return
	}

	origin, key := testRegistration(t)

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

func TestReceiverCrash(t *testing.T) {
	const server = "SANDWICH_TEST_CRASH_ORIGIN"
	const interrupted = 42

	if origin := os.Getenv(server); origin != "" {
		startReceiver(t, origin)

		// 正常終了時のDB切断や排他解除に依存していないことを確認する。
		os.Exit(interrupted)
	}

	origin, key := testRegistration(t)

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestReceiverCrash$")
	cmd.Env = append(os.Environ(), server+"="+origin)
	out, err := cmd.CombinedOutput()

	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != interrupted {
		t.Fatalf("受信中のプロセス終了を再現できない: %v %s", err, out)
	}

	verifyResume(t, resumeCheck{origin: origin, expected: key})
}

func testRegistration(t *testing.T) (string, string) {
	t.Helper()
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

	if err := devices.profile.store.SetReceiver(t.Context(), pairing.Reception{Sealed: devices.profile.sealed, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	key := authentication.Identity(devices.profile.key).Key

	return origin, key
}

type resumeCheck struct{ origin, expected string }

func verifyResume(t *testing.T, check resumeCheck) {
	t.Helper()
	origin, expected := check.origin, check.expected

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

func startReceiver(t *testing.T, origin string) {
	t.Helper()
	devices := NewDevices(origin)

	receiver, err := devices.Receiver(t.Context())
	if err != nil || receiver == nil {
		t.Fatal("終了前に受信登録を確保できない", err)
	}
}
