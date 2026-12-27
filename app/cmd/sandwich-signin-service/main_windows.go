//go:build windows && amd64

package main

import (
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/signinagent"
)

func main() {
	if err := signinagent.RunService(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}
