package main

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/milkeclair/sandwich/signaling/version"
)

var platformPattern = regexp.MustCompile(`^(darwin-(arm64|amd64)|windows-(arm64|amd64)|linux-amd64|android-arm64)$`)

func signingKey() (ed25519.PrivateKey, error) {
	raw, err := read(os.Getenv("UPDATE_SIGNING_FILE"))
	if err != nil {
		return nil, err
	}
	defer clear(raw)

	block, _ := pem.Decode(raw)
	if block == nil || block.Type != "PRIVATE KEY" {
		return nil, errSigning
	}

	defer clear(block.Bytes)

	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errSigning
	}

	key, validKey := parsed.(ed25519.PrivateKey)
	if !validKey {
		return nil, errSigning
	}

	public, ok := key.Public().(ed25519.PublicKey)
	if !ok || hex.EncodeToString(public) != os.Getenv(keyName) {
		clear(key)

		return nil, errSigning
	}

	return key, nil
}

func publish(args []string) error {
	const limit = 256 * 1024 * 1024

	build := os.Getenv(versionKey)
	if len(args) != tripleSize || !platformPattern.MatchString(args[0]) || version.Code(build) == 0 {
		return errPackage
	}

	key, err := signingKey()
	if err != nil {
		return err
	}
	defer clear(key)

	artifact, err := read(args[1])
	if err != nil {
		return err
	}

	if len(artifact) == 0 || len(artifact) > limit {
		return errPackage
	}

	body := fmt.Sprintf("sandwich-v1 %s %s %s", args[0], build, digest(artifact))
	signature := ed25519.Sign(key, []byte(body))
	index := body + "\n" + hex.EncodeToString(signature)

	return saveUpdate(filepath.Join(filepath.Clean(args[2]), args[0]), signed{artifact: artifact, index: index})
}

type signed struct {
	artifact []byte
	index    string
}

func saveUpdate(prefix string, files signed) error {
	if err := ensureDir(filepath.Dir(prefix)); err != nil {
		return err
	}

	if err := write(prefix+".bin", files.artifact); err != nil {
		return err
	}

	return write(prefix+".txt", []byte(files.index))
}
