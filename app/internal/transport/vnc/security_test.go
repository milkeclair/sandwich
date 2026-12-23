package vnc

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestNegotiation(t *testing.T) {
	transcript := "RFB 003.008\n\x02\x01\x13\x00\x02\x00\x02\x00\x00\x01\x06\x00\x00\x01\x00\x01"
	reader := iotest.OneByteReader(strings.NewReader(transcript))

	var sent bytes.Buffer
	if err := negotiate(wire{reader, &sent}); err != nil {
		t.Fatal(err)
	}

	if sent.String() != "RFB 003.008\n\x13\x00\x02\x00\x00\x01\x06" {
		t.Fatalf("方式の選択が不正です %x", sent.Bytes())
	}
}

func TestNoAuthentication(t *testing.T) {
	input := strings.NewReader("RFB 003.008\n\x01\x01")
	if err := negotiate(wire{input, io.Discard}); !errors.Is(err, ErrSecurity) {
		t.Fatal(err)
	}
}

func TestNoCertificate(t *testing.T) {
	input := strings.NewReader("\x02\x00\x00\x01\x00\x00\x00\x01\x03")
	if err := selectTLS(wire{input, io.Discard}); !errors.Is(err, ErrSecurity) {
		t.Fatal(err)
	}
}

func TestRefusedTLS(t *testing.T) {
	input := strings.NewReader("\x01\x00\x00\x01\x06\x00")
	if err := selectTLS(wire{input, io.Discard}); !errors.Is(err, ErrSecurity) {
		t.Fatal(err)
	}
}

func TestTruncatedOffer(t *testing.T) {
	input := strings.NewReader("\x02\x00\x00\x01\x06\x00")
	if err := selectTLS(wire{input, io.Discard}); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}
