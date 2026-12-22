//go:build freerdp && cgo

package rdp

import "C"

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"unsafe"
)

//export verifyChain
func verifyChain(host *C.char, data unsafe.Pointer, size C.size_t) C.int {
	const maxChain = 1 << 20
	if host == nil || data == nil || size == 0 || size > maxChain {
		return 0
	}
	if !trusted(C.GoString(host), C.GoBytes(data, C.int(size)), nil) {
		return 0
	}
	// FreeRDPの「この接続だけ許可」。別の接続に検証結果を持ち越さない。
	const sessionOnly = 2
	return sessionOnly
}

func trusted(host string, chain []byte, roots *x509.CertPool) bool {
	if host == "" || !bytes.HasPrefix(chain, []byte("-----BEGIN CERTIFICATE-----")) {
		return false
	}
	// pem.Decode は壊れたブロックを読み飛ばすため、先頭の証明書だけを渡す。
	end := []byte("-----END CERTIFICATE-----")
	first, rest, found := bytes.Cut(chain, end)
	if !found || bytes.Contains(first[1:], []byte("-----BEGIN ")) {
		return false
	}
	block, _ := pem.Decode(chain[:len(first)+len(end)])
	if block == nil || block.Type != "CERTIFICATE" {
		return false
	}
	leaf, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return false
	}
	intermediates := x509.NewCertPool()
	if len(bytes.TrimSpace(rest)) > 0 && !intermediates.AppendCertsFromPEM(rest) {
		return false
	}
	_, err = leaf.Verify(x509.VerifyOptions{DNSName: host, Roots: roots, Intermediates: intermediates})
	return err == nil
}
