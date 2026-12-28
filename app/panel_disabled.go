//go:build !freerdp || !cgo

package main

import "github.com/milkeclair/sandwich/app/internal/security/authentication"

type handoffSource struct {
	source authentication.Purpose
}

func (*runtimeState) bindDesktop() {}
