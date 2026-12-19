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
	publish(t, file, out, keyFile, feed.Key, "10")
	index, err := os.ReadFile(filepath.Join(out, target()+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	digest, err := feed.verify(string(index))
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(out, target()+".bin"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	if digest != hex.EncodeToString(sum[:]) || string(body) != string(app) {
		t.Fatal("配布物と署名の不一致")
	}
}

func publish(t *testing.T, file, out, keyFile, public, version string) {
	t.Helper()
	cmd := exec.Command("node", "../../../build/publish.mjs", target(), file, out)
	cmd.Env = append(os.Environ(), "UPDATE_BUILD="+version, "UPDATE_SIGNING_FILE="+keyFile, "UPDATE_PUBLIC_KEY="+public)
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", log, err)
	}
}

func TestPublishReplaces(t *testing.T) {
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
	out := filepath.Join(dir, "updates")
	if err := os.WriteFile(file, []byte("first"), privateFile); err != nil {
		t.Fatal(err)
	}
	publish(t, file, out, keyFile, hex.EncodeToString(pub), "10")
	if err := os.WriteFile(file, []byte("second"), privateFile); err != nil {
		t.Fatal(err)
	}
	publish(t, file, out, keyFile, hex.EncodeToString(pub), "11")
	entries, err := os.ReadDir(out)
	if err != nil || len(entries) != 2 {
		t.Fatal("旧版が残っています", entries, err)
	}
	body, err := os.ReadFile(filepath.Join(out, target()+".bin"))
	if err != nil || string(body) != "second" {
		t.Fatal("最新版を取得できません", err)
	}
}
