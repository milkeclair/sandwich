//go:build freerdp && cgo && !android

package main

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

func TestPanelHostname(t *testing.T) {
	var end desktopEvent
	end.classify(rdp.ErrHostname)

	if end.Reason != "certificate_name" {
		t.Fatal(end.Reason)
	}
}

func TestPanelIssuer(t *testing.T) {
	var end desktopEvent
	end.classify(rdp.ErrIssuer)

	if end.Reason != "certificate_issuer" {
		t.Fatal(end.Reason)
	}
}

func TestPanelValidity(t *testing.T) {
	var end desktopEvent
	end.classify(rdp.ErrValidity)

	if end.Reason != "certificate_validity" {
		t.Fatal(end.Reason)
	}
}

func TestPanelCertificate(t *testing.T) {
	var end desktopEvent
	end.classify(rdp.ErrCertificate)

	if end.Reason != "certificate" {
		t.Fatal(end.Reason)
	}
}
