//go:build windows || (linux && !android)

package update

import (
	"context"
	"os"
)

const executable = 0o755

func launcher(path string) string { return path }

func installed() (string, error) { return os.Executable() }

func (pkg downloaded) prepare(_ context.Context) (string, error) {
	path := pkg.path

	return path, os.Chmod(path, executable)
}
