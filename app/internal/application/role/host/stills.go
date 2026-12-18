//go:build (!windows && !darwin && !linux) || ios || (!cgo && !android)

package host

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/device/capture/platform"
)

type stills struct{}

func newSource() (source, string)                                        { return stills{}, "" }
func (stills) reset()                                                    {}
func (stills) keyframe()                                                 {}
func (stills) snapshot(d capture.Display, _ int) ([]byte, time.Duration) { return platform.Snapshot(d) }
