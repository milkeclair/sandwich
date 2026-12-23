//go:build !windows && (!linux || android)

package standby

import "errors"

func prepareListener() (listener, func(), error) {
	return listener{}, nil, errors.ErrUnsupported
}
