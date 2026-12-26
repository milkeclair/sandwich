//go:build linux && !android

package standby

import (
	"os"
	"path/filepath"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func seatEndpoint() (endpointGuard, error) {
	dir := os.Getenv("STATE_DIRECTORY")
	if !filepath.IsAbs(dir) || dir != os.Getenv("XDG_CONFIG_HOME") {
		return endpointGuard{}, os.ErrPermission
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return endpointGuard{}, err
	}

	defer func() { _ = root.Close() }()

	const name = "sandwich/endpoint"

	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return endpointGuard{}, os.ErrPermission
	}

	raw, err := root.ReadFile(name)
	if err != nil {
		return endpointGuard{}, err
	}

	origin := signaling.Address(string(raw))
	if origin == "" {
		return endpointGuard{}, os.ErrInvalid
	}

	return endpointGuard{file: filepath.Join(dir, name), origin: origin}, nil
}
