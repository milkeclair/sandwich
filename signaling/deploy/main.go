package main

import (
	"fmt"
	"os"

	"github.com/milkeclair/sandwich/signaling/provision"
)

func main() {
	if err := provision.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
