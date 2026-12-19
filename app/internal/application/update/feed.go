// Package update は配布元の署名を確認してから更新を準備します。
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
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

// Feed は専用版に固定した配布元と署名検証用の公開鍵を持ちます。
type Feed struct {
	URL, Key, Build string
}

func target() string { return runtime.GOOS + "-" + runtime.GOARCH }

func (f Feed) verify(index string) (string, error) {
	body, sig, ok := strings.Cut(index, "\n")
	key, err := hex.DecodeString(f.Key)
	if !ok || err != nil || len(key) != ed25519.PublicKeySize {
		return "", errInvalid
	}
	signature, err := hex.DecodeString(sig)
	if err != nil || !ed25519.Verify(key, []byte(body), signature) {
		return "", errInvalid
	}
	parts := strings.Split(body, " ")
	if len(parts) != 4 || parts[0] != "sandwich-v1" || parts[1] != target() {
		return "", errInvalid
	}
	current, err := strconv.Atoi(f.Build)
	if err != nil || current < 1 {
		return "", errInvalid
	}
	next, err := strconv.Atoi(parts[2])
	if err != nil || next < 1 {
		return "", errInvalid
	}
	if next <= current {
		return "", nil
	}
	digest, err := hex.DecodeString(parts[3])
	if err != nil || len(digest) != sha256.Size {
		return "", errInvalid
	}
	return parts[3], nil
}

func (f Feed) fetch(ctx context.Context, name string, dst io.Writer, limit int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL+name, nil)
	if err != nil || req.URL.Scheme != "https" || req.URL.User != nil {
		return errInvalid
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return errFetch
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK || res.ContentLength > limit {
		return errFetch
	}
	n, err := io.Copy(dst, io.LimitReader(res.Body, limit+1))
	if err != nil || n > limit || n == 0 {
		return errFetch
	}
	return nil
}

func (f Feed) check(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, checkLimit)
	defer cancel()
	var index strings.Builder
	if err := f.fetch(ctx, target()+".txt", &index, maxIndex); err != nil {
		return "", err
	}
	return f.verify(index.String())
}

// Download は新しい版がある場合だけ空の専用ディレクトリに保存します。
func (f Feed) Download(ctx context.Context, path string) (bool, error) {
	if f.URL == "" {
		return false, nil
	}
	digest, err := f.check(ctx)
	if err != nil || digest == "" {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, downloadLimit)
	defer cancel()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, privateFile)
	if err != nil {
		return false, err
	}
	hash := sha256.New()
	err = f.fetch(ctx, digest, io.MultiWriter(file, hash), maxSize)
	closeErr := file.Close()
	if err != nil {
		return false, err
	}
	if closeErr != nil {
		return false, closeErr
	}
	if hex.EncodeToString(hash.Sum(nil)) != digest {
		return false, errInvalid
	}
	return true, nil
}
