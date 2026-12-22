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
	accessOrigin    string
	read            func() (string, error)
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

// WithAccess は初期の仲介先を使用中のときだけ認証の読み取りを許可します。
func (f Feed) WithAccess(current string, read func() (string, error)) Feed {
	f.read = nil
	if f.accessOrigin != "" && f.accessOrigin == current {
		f.read = read
	}

	return f
}

func (f Feed) request(ctx context.Context, name string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL+name, nil)
	if err != nil || req.URL.Scheme != "https" || req.URL.User != nil {
		return nil, errInvalid
	}

	if f.accessOrigin == "" {
		return req, nil
	}

	if f.read == nil || f.accessOrigin != "https://"+req.URL.Host+"/" || f.URL != f.accessOrigin+"updates/" {
		return nil, errInvalid
	}

	if name != target()+".txt" && name != target()+".bin" {
		return nil, errInvalid
	}

	value, err := f.read()
	if err != nil || value == "" {
		return nil, errFetch
	}

	cookie := &http.Cookie{Name: "CF_Authorization", Value: value}
	if cookie.Valid() != nil {
		return nil, errInvalid
	}

	req.AddCookie(cookie)

	return req, nil
}

func (f Feed) fetch(ctx context.Context, name string, dst io.Writer, limit int64) error {
	req, err := f.request(ctx, name)
	if err != nil {
		return err
	}

	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	response, err := client.Do(req)
	if err != nil {
		return errFetch
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK || response.ContentLength > limit {
		return errFetch
	}

	n, err := io.Copy(dst, io.LimitReader(response.Body, limit+1))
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
func (f Feed) Download(ctx context.Context, path string) (string, error) {
	if f.URL == "" {
		return "", nil
	}

	digest, err := f.check(ctx)
	if err != nil || digest == "" {
		return "", err
	}

	ctx, cancel := context.WithTimeout(ctx, downloadLimit)
	defer cancel()

	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, privateFile)
	if err != nil {
		return "", err
	}

	hash := sha256.New()
	err = f.fetch(ctx, target()+".bin", io.MultiWriter(file, hash), maxSize)
	closeErr := file.Close()

	if err != nil {
		return "", err
	}

	if closeErr != nil {
		return "", closeErr
	}

	if hex.EncodeToString(hash.Sum(nil)) != digest {
		return "", errInvalid
	}

	return digest, nil
}
