package standby

import (
	"os"
	"path/filepath"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

type endpointGuard struct {
	file, origin string
	check        func() error
}

func (endpoint endpointGuard) marker() string {
	return filepath.Join(filepath.Dir(endpoint.file), "receiving-stopped")
}

func guard(endpoint endpointGuard) func() error {
	file, origin, check := endpoint.file, endpoint.origin, endpoint.check
	marker := endpoint.marker()

	return func() error {
		if !filepath.IsAbs(file) {
			return os.ErrInvalid
		}

		if _, err := os.Lstat(marker); !os.IsNotExist(err) {
			return os.ErrPermission
		}

		info, err := os.Lstat(file)
		if err != nil || !info.Mode().IsRegular() {
			return os.ErrPermission
		}

		raw, err := os.ReadFile(file)
		if err != nil || origin == "" || signaling.Address(string(raw)) != origin {
			return os.ErrPermission
		}

		return check()
	}
}
