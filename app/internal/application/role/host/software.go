//go:build (!windows && !android) || !cgo || (windows && !amd64)

package host

import "github.com/milkeclair/sandwich/app/internal/device/capture"

func hardwareSource(_ capture.Layout) source { return nil }
