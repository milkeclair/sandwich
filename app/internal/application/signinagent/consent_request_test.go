//go:build windows && amd64

package signinagent

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
)

func TestConsentAuthorization(t *testing.T) {
	const approved = "12345678-1234-4321-8123-123456789012"

	var wire bytes.Buffer
	if err := WriteConsentRequest(&wire, approved); err != nil {
		t.Fatal(err)
	}

	request, err := ReadConsentRequest(&wire)
	if err != nil || request.String() != approved || wire.Len() != 0 {
		t.Fatal("承認対象の共有が一致しない", err)
	}

	if err := WriteConsentRequest(&wire, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, os.ErrInvalid) || wire.Len() != 0 {
		t.Fatal("共有が未指定の要求を書き出した", err)
	}

	if _, err := ReadConsentRequest(bytes.NewReader([]byte{consentRequestVersion})); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal("途中で切れた要求を受理した", err)
	}

	var invalid [17]byte

	invalid[0] = consentRequestVersion
	if _, err := ReadConsentRequest(bytes.NewReader(invalid[:])); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("共有が未指定の要求を受理した", err)
	}
}
