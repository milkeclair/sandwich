//go:build !windows || !amd64 || !cgo

package standby

import (
	"context"
	"errors"
)

func RunConsoleLogin(context.Context, string, string) error { return errors.ErrUnsupported }
