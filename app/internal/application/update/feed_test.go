package update

import (
	"crypto/ed25519"
	"encoding/hex"
	"strings"
	"testing"
)

type release struct{ platform, build string }

func signed(t *testing.T, version release) (Feed, string) {
	t.Helper()

	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	body := "sandwich-v1 " + version.platform + " " + version.build + " " + strings.Repeat("ab", 32)

	return Feed{Build: "v0.0.3", Key: hex.EncodeToString(pub)}, body + "\n" + hex.EncodeToString(ed25519.Sign(key, []byte(body)))
}

func TestNewer(t *testing.T) {
	f, index := signed(t, release{platform: target(), build: "v0.0.10"})
	if got, err := f.parse(index); err != nil || got.digest != strings.Repeat("ab", 32) {
		t.Fatal(got, err)
	}
}

func TestOlder(t *testing.T) {
	f, index := signed(t, release{platform: target(), build: "v0.0.2"})
	if got, err := f.parse(index); err != nil || got.digest != "" {
		t.Fatal(got, err)
	}
}

func TestSame(t *testing.T) {
	f, index := signed(t, release{platform: target(), build: "v0.0.3"})
	if got, err := f.parse(index); err != nil || got.digest != "" {
		t.Fatal(got, err)
	}
}

func TestTampered(t *testing.T) {
	f, index := signed(t, release{platform: target(), build: "v0.0.4"})
	if _, err := f.parse(strings.Replace(index, " v0.0.4 ", " v0.0.5 ", 1)); err == nil {
		t.Fatal("改変された版番号")
	}
}

func TestPlatform(t *testing.T) {
	f, index := signed(t, release{platform: "other", build: "v0.0.4"})
	if _, err := f.parse(index); err == nil {
		t.Fatal("異なるOS")
	}
}

func TestOtherKey(t *testing.T) {
	f, _ := signed(t, release{platform: target(), build: "v0.0.4"})

	_, index := signed(t, release{platform: target(), build: "v0.0.4"})
	if _, err := f.parse(index); err == nil {
		t.Fatal("別の署名者")
	}
}
