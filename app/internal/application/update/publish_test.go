//go:build integration

package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type publisher struct {
	file, out, keyFile, public string
}

func newPublisher(t *testing.T) publisher {
	t.Helper()
	dir := t.TempDir()

	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	keyFile := filepath.Join(dir, "sign.pem")

	pemKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded})
	if err := os.WriteFile(keyFile, pemKey, privateFile); err != nil {
		t.Fatal(err)
	}

	return publisher{file: filepath.Join(dir, "artifact"), out: filepath.Join(dir, "updates"), keyFile: keyFile, public: hex.EncodeToString(pub)}
}

func (p publisher) publish(t *testing.T, version string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "run", "-p", "1", "../../../build", "publish", target(), p.file, p.out)

	cmd.Env = append(os.Environ(), "UPDATE_VERSION="+version, "UPDATE_SIGNING_FILE="+p.keyFile, "UPDATE_PUBLIC_KEY="+p.public)
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", log, err)
	}
}

func TestPublishedIndex(t *testing.T) {
	release := newPublisher(t)

	app := []byte("release package")
	if err := os.WriteFile(release.file, app, privateFile); err != nil {
		t.Fatal(err)
	}

	feed := Feed{Build: "v0.0.9", Key: release.public}
	release.publish(t, "v0.0.10")

	index, err := os.ReadFile(filepath.Join(release.out, target()+".txt"))
	if err != nil {
		t.Fatal(err)
	}

	entry, err := feed.parse(string(index))
	if err != nil {
		t.Fatal(err)
	}

	body, err := os.ReadFile(filepath.Join(release.out, target()+".bin"))
	if err != nil {
		t.Fatal(err)
	}

	sum := sha256.Sum256(body)
	if entry.digest != hex.EncodeToString(sum[:]) || string(body) != string(app) {
		t.Fatal("配布物と署名の不一致")
	}
}

func TestPublishReplaces(t *testing.T) {
	release := newPublisher(t)
	if err := os.WriteFile(release.file, []byte("first"), privateFile); err != nil {
		t.Fatal(err)
	}

	release.publish(t, "v0.0.10")

	if err := os.WriteFile(release.file, []byte("second"), privateFile); err != nil {
		t.Fatal(err)
	}

	release.publish(t, "v0.0.11")

	entries, err := os.ReadDir(release.out)
	if err != nil || len(entries) != 2 {
		t.Fatal("旧版が残っています", entries, err)
	}

	body, err := os.ReadFile(filepath.Join(release.out, target()+".bin"))
	if err != nil || string(body) != "second" {
		t.Fatal("最新版を取得できません", err)
	}
}
