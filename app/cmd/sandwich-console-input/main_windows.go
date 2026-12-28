//go:build windows && amd64

package main

import (
	"context"
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/consoleagent"
)

func main() {
	if err := consoleagent.Serve(context.Background(), os.Args[1:]); err != nil {
		os.Exit(1)
	}
}
