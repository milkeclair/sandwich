//go:build !linux || android

package standby

import (
	"context"
	"errors"
)

func CheckSeat(_ context.Context, _ []string) error { return errors.ErrUnsupported }

func RunSeat(_ context.Context, _ []string) error { return errors.ErrUnsupported }
