//go:build !windows && (!linux || android)

package standby

import (
	"context"
	"errors"
)

func prepareListener(_ context.CancelFunc) (listener, func(), error) {
	return listener{}, nil, errors.ErrUnsupported
}
