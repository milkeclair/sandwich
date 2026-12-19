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

func TestPublishedIndex(t *testing.T) {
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
	data := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded})
	if err := os.WriteFile(keyFile, data, privateFile); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "artifact")
	app := []byte("release package")
	if err := os.WriteFile(file, app, privateFile); err != nil {
		t.Fatal(err)
	}
	feed := Feed{Build: "9", Key: hex.EncodeToString(pub)}
	out := filepath.Join(dir, "updates")
	cmd := exec.Command("node", "../../../build/publish.mjs", target(), file, out)
	cmd.Env = append(os.Environ(), "UPDATE_BUILD=10", "UPDATE_SIGNING_FILE="+keyFile, "UPDATE_KEY="+feed.Key)
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", log, err)
	}
	index, err := os.ReadFile(filepath.Join(out, target()+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	digest, err := feed.verify(string(index))
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(out, digest))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	if digest != hex.EncodeToString(sum[:]) || string(body) != string(app) {
		t.Fatal("配布物と署名の不一致")
	}
}
