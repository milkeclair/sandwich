//go:build (!windows && !darwin) || ios || !cgo

package host

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

type stills struct{}

func newSource() (source, bool)                                   { return stills{}, false }
func (stills) reset()                                             {}
func (stills) snapshot(d capture.Display) ([]byte, time.Duration) { return platform.Snapshot(d) }
