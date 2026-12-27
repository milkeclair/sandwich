//go:build !windows || !cgo || !amd64

package host

import "github.com/milkeclair/sandwich/app/internal/device/capture"

func (*video) selectEncoder(_ capture.Layout) error { return nil }
