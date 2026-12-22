package update

import (
	"crypto/ed25519"
	"encoding/hex"
	"strings"
	"testing"
)

func signed(t *testing.T, platform, build string) (Feed, string) {
	t.Helper()

	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	body := "sandwich-v1 " + platform + " " + build + " " + strings.Repeat("ab", 32)

	return Feed{Build: "3", Key: hex.EncodeToString(pub)}, body + "\n" + hex.EncodeToString(ed25519.Sign(key, []byte(body)))
}

func TestNewer(t *testing.T) {
	f, index := signed(t, target(), "10")
	if got, err := f.verify(index); err != nil || got != strings.Repeat("ab", 32) {
		t.Fatal(got, err)
	}
}

func TestOlder(t *testing.T) {
	f, index := signed(t, target(), "2")
	if got, err := f.verify(index); err != nil || got != "" {
		t.Fatal(got, err)
	}
}

func TestSame(t *testing.T) {
	f, index := signed(t, target(), "3")
	if got, err := f.verify(index); err != nil || got != "" {
		t.Fatal(got, err)
	}
}

func TestTampered(t *testing.T) {
	f, index := signed(t, target(), "4")
	if _, err := f.verify(strings.Replace(index, " 4 ", " 5 ", 1)); err == nil {
		t.Fatal("改変された版番号")
	}
}

func TestPlatform(t *testing.T) {
	f, index := signed(t, "other", "4")
	if _, err := f.verify(index); err == nil {
		t.Fatal("異なるOS")
	}
}

func TestOtherKey(t *testing.T) {
	f, _ := signed(t, target(), "4")

	_, index := signed(t, target(), "4")
	if _, err := f.verify(index); err == nil {
		t.Fatal("別の署名者")
	}
}
