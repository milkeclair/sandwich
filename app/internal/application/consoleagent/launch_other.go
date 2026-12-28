//go:build !windows || !amd64

package consoleagent

import (
	"context"
	"os"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func Prepare(context.Context, func() bool) (input.AdministrativeChannel, error) {
	return nil, os.ErrPermission
}

func ConnectAdministrative(context.Context, func() bool) (input.AdministrativeChannel, error) {
	return nil, os.ErrPermission
}
