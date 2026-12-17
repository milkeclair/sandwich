//go:build !linux || android || !cgo

package host

import "context"

func (d *desktop) open(_ context.Context) bool { return true }
