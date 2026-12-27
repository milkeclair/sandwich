//go:build windows && amd64 && cgo

package main

import (
	"context"
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/signinagent"
)

func main() {
	if err := signinagent.Capture(context.Background(), os.Args[1:]); err != nil {
		os.Exit(1)
	}
}
