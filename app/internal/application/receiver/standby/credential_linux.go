//go:build linux && !android

package standby

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
	"github.com/milkeclair/sandwich/app/internal/wailsapi"
)

func prepareCredential(ctx context.Context, write bool) error {
	dir, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(dir) {
		return os.ErrInvalid
	}

	raw, err := os.ReadFile(filepath.Join(dir, "sandwich", "endpoint"))
	if err != nil {
		return err
	}

	origin := signaling.Address(string(raw))
	if origin == "" {
		return os.ErrInvalid
	}

	var output io.Writer

	if write {
		info, err := os.Stdout.Stat()
		if err != nil || info.Mode()&os.ModeNamedPipe == 0 {
			return os.ErrPermission
		}

		output = os.Stdout
	}

	name, err := wailsapi.RecoveryCredential(ctx, origin, output)
	if err != nil || write {
		return err
	}

	_, err = fmt.Fprintln(os.Stdout, name)

	return err
}
