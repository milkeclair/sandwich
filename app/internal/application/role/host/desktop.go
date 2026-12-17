//go:build !linux || android || !cgo

package host

import "context"

func (d *desktop) open(ctx context.Context) bool { return true }
