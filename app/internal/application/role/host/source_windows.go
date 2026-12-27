//go:build windows && amd64 && cgo

package host

import "github.com/milkeclair/sandwich/app/internal/device/capture/platform"

func newSource() (source, string) { return &vp9Source{native: &platform.Desktop{}}, "VP9" }
