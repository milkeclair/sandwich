//go:build freerdp && cgo

package rdp

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"testing"
	"time"
)

func certificate(t *testing.T) ([]byte, *x509.CertPool) {
	t.Helper()
	pair, roots := testPair(t)

	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Certificate[0]}), roots
}

func testPair(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()

	return pairAt(t, time.Now())
}

func pairAt(t *testing.T, now time.Time) (tls.Certificate, *x509.CertPool) {
	t.Helper()

	public, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	spec := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"pc.example"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	der, err := x509.CreateCertificate(rand.Reader, spec, spec, public, key)
	if err != nil {
		t.Fatal(err)
	}

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}

	roots := x509.NewCertPool()
	roots.AddCert(cert)

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, roots
}

func TestTrusted(t *testing.T) {
	cert, roots := certificate(t)
	if verifyHost("pc.example", cert, roots) != nil {
		t.Fatal("信頼済みの証明書を拒否しました")
	}
}

func TestDifferentHost(t *testing.T) {
	cert, roots := certificate(t)
	if verifyHost("other.example", cert, roots) == nil {
		t.Fatal("別の接続先の証明書を受理しました")
	}
}

func TestUnknownRoot(t *testing.T) {
	cert, _ := certificate(t)
	if verifyHost("pc.example", cert, x509.NewCertPool()) == nil {
		t.Fatal("未登録の証明書を受理しました")
	}
}

func TestMissingHost(t *testing.T) {
	cert, roots := certificate(t)
	if verifyHost("", cert, roots) == nil {
		t.Fatal("名前を照合せず証明書を受理しました")
	}
}

func TestBrokenLeaf(t *testing.T) {
	cert, roots := certificate(t)

	chain := append([]byte("-----BEGIN CERTIFICATE-----\ninvalid\n-----END CERTIFICATE-----\n"), cert...)
	if verifyHost("pc.example", chain, roots) == nil {
		t.Fatal("先頭の証明書が不正な場合に後続の証明書を受理しました")
	}
}

func TestExpiredPrompt(t *testing.T) {
	pair, roots := pairAt(t, time.Now().Add(-2*time.Hour))
	client := newClient(t)
	client.roots = roots

	if err := client.handshake(t, pair); !errors.Is(err, ErrValidity) {
		t.Fatal(err)
	}
}

func TestCertificateDetails(t *testing.T) {
	err := certificateError(x509.HostnameError{Host: "private.example"})

	if !errors.Is(err, ErrCertificate) || err.Error() != ErrHostname.Error() {
		t.Fatal("接続先の値を含まない固定エラーに変換できません")
	}
}
