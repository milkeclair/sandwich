// Package update は配布元の署名を確認してから更新を準備します。
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	privateFile   = 0o600
	maxSize       = 256 << 20
	maxIndex      = 1024
	checkLimit    = 5 * time.Second
	downloadLimit = 2 * time.Minute
)

// Feed は更新署名を検証する公開鍵と現在の版番号を持ちます。
type Feed struct{ Key, Build string }

func target() string { return runtime.GOOS + "-" + runtime.GOARCH }

func (f Feed) parse(index string) (manifest, error) {
	body, sig, ok := strings.Cut(index, "\n")

	key, err := hex.DecodeString(f.Key)
	if !ok || err != nil || len(key) != ed25519.PublicKeySize {
		return manifest{}, errInvalid
	}

	signature, err := hex.DecodeString(sig)
	if err != nil || !ed25519.Verify(key, []byte(body), signature) {
		return manifest{}, errInvalid
	}

	parts := strings.Split(body, " ")
	if len(parts) != 4 || parts[0] != "sandwich-v1" || parts[1] != target() {
		return manifest{}, errInvalid
	}

	return f.newer(parts)
}

func (f Feed) newer(parts []string) (manifest, error) {
	current, err := strconv.Atoi(f.Build)
	if err != nil || current < 1 {
		return manifest{}, errInvalid
	}

	next, err := strconv.Atoi(parts[2])
	if err != nil || next < 1 {
		return manifest{}, errInvalid
	}

	if next <= current {
		return manifest{}, nil
	}

	digest, err := hex.DecodeString(parts[3])
	if err != nil || len(digest) != sha256.Size {
		return manifest{}, errInvalid
	}

	return manifest{number: parts[2], digest: parts[3]}, nil
}

func (f Feed) check(ctx context.Context) (manifest, error) {
	ctx, cancel := context.WithTimeout(ctx, checkLimit)
	defer cancel()

	var index strings.Builder
	if err := f.fetch(ctx, download{name: target() + ".txt", dst: &index, limit: maxIndex}); err != nil {
		return manifest{}, err
	}

	return f.parse(index.String())
}

// Download は新しい版がある場合だけ空の専用ディレクトリに保存します。
func (f Feed) Download(ctx context.Context, path string) (string, error) {
	if !f.Enabled() {
		return "", nil
	}

	entry, err := f.check(ctx)
	if err != nil || entry.digest == "" {
		return "", err
	}

	ctx, cancel := context.WithTimeout(ctx, downloadLimit)
	defer cancel()

	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, privateFile)
	if err != nil {
		return "", err
	}

	hash := sha256.New()
	err = f.fetch(ctx, download{name: asset(target()), dst: io.MultiWriter(file, hash), limit: maxSize})
	closeErr := file.Close()

	if err != nil {
		return "", err
	}

	if closeErr != nil {
		return "", closeErr
	}

	if hex.EncodeToString(hash.Sum(nil)) != entry.digest {
		return "", errInvalid
	}

	return entry.digest, nil
}
