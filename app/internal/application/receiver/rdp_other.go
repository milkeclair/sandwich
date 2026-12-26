//go:build !windows

package receiver

import (
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func bindWindowsRDP(_ *signaling.Client, _ *wailsapi.Devices) {}
