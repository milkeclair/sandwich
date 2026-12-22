//go:build !windows && (!linux || android)

package standby

import (
	"context"
	"errors"
)

// Run はOS起動時の受付が未対応の環境で通常共有に切り替わるのを防ぐ。
func Run(context.Context, string, string) error {
	return errors.ErrUnsupported
}
