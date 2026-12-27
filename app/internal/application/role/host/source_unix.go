//go:build cgo && (linux || (darwin && !ios))

package host

import "github.com/milkeclair/sandwich/app/internal/device/capture/platform"

func newSource() (source, string) { return &vp9Source{frame: platform.NewReader()}, "VP9" }
