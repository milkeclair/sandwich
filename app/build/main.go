// Command build は配布物の検査、依存キャッシュ、更新署名を扱う。
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/milkeclair/sandwich/signaling/version"
)

const (
	pairSize    = 2
	tripleSize  = 3
	macOS       = "darwin"
	privateFile = 0o600
	privateDir  = 0o700
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errArguments
	}

	switch args[0] {
	case "code":
		return printCode(args)
	case "flags":
		return printFlags()
	case "edition":
		return checkEdition(os.LookupEnv)
	case "publish":
		return publish(args[1:])
	case "notices":
		if len(args) != pairSize {
			return errArguments
		}

		return notices(args[1])
	case "bundle":
		return bundle(args[1:])
	default:
		return cache(args)
	}
}

func digest(content []byte) string {
	sum := sha256.Sum256(content)

	return hex.EncodeToString(sum[:])
}

func printCode(args []string) error {
	if len(args) != pairSize || version.Code(args[1]) == 0 {
		return errArguments
	}

	_, err := fmt.Println(version.Code(args[1]))

	return err
}

func printFlags() error {
	if err := checkEdition(os.LookupEnv); err != nil {
		return err
	}

	_, err := fmt.Println(updateFlags())

	return err
}
