package main

import (
	_ "embed"
	"os"
	"path/filepath"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

//go:embed ui/setup.html
var setupPage string

const (
	privateDir  = 0o700
	privateFile = 0o600
)

func configured(file, preset string) string {
	raw, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		target := signaling.Address(preset)
		if target == "" || save(file, target) != nil {
			return ""
		}

		return target
	}

	if err != nil {
		return ""
	}

	return signaling.Address(string(raw))
}

func save(file, target string) error {
	if err := os.MkdirAll(filepath.Dir(file), privateDir); err != nil {
		return err
	}

	return os.WriteFile(file, []byte(target), privateFile)
}
