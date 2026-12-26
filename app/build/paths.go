package main

import (
	"errors"
	"os"
	"path/filepath"
)

func read(file string) ([]byte, error) {
	parent, err := os.OpenRoot(filepath.Dir(file))
	if err != nil {
		return nil, err
	}

	defer func() { _ = parent.Close() }()

	return parent.ReadFile(filepath.Base(file))
}

func write(file string, content []byte) error {
	parent, err := os.OpenRoot(filepath.Dir(file))
	if err != nil {
		return err
	}

	defer func() { _ = parent.Close() }()

	return parent.WriteFile(filepath.Base(file), content, privateFile)
}

func ensureDir(dir string) error {
	full, err := filepath.Abs(dir)
	if err != nil {
		return err
	}

	return createDirectory(full)
}

func createDirectory(full string) error {
	for base := full; ; base = filepath.Dir(base) {
		parent, err := os.OpenRoot(base)
		if err == nil {
			defer func() { _ = parent.Close() }()

			relative, err := filepath.Rel(base, full)
			if err != nil {
				return err
			}

			return parent.MkdirAll(relative, privateDir)
		}

		if !errors.Is(err, os.ErrNotExist) || filepath.Dir(base) == base {
			return err
		}
	}
}
