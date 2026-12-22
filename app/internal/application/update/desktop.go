//go:build !android

package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Start は取得後に画面へ適用可否を問い合わせ、接続が始まっていれば見送ります。
func (f Feed) Start(ctx context.Context, confirm func() (bool, bool)) (bool, error) {
	if f.URL == "" || os.Getenv("SANDWICH_RESTART") == "1" {
		return false, nil
	}

	current, err := installed()
	if err != nil {
		return false, err
	}

	original, err := os.Lstat(current)
	if err != nil {
		return false, err
	}

	dir, err := os.MkdirTemp(filepath.Dir(current), ".sandwich-*")
	if err != nil {
		return false, err
	}

	defer func() {
		if _, err := os.Lstat(filepath.Join(dir, "previous")); os.IsNotExist(err) {
			_ = os.RemoveAll(dir)
		}
	}()
	path := filepath.Join(dir, "package")

	digest, err := f.Download(ctx, path)
	if digest == "" || err != nil {
		return false, err
	}

	release, err := exclusive(current)
	if err != nil {
		return false, err
	}
	defer release()

	allow, resume := confirm()
	if !allow || ctx.Err() != nil {
		return false, ctx.Err()
	}

	if err := validate(current, original, path, digest); err != nil {
		return false, err
	}

	next, err := prepare(current, path)
	if err != nil {
		return false, err
	}

	if ctx.Err() != nil {
		return false, ctx.Err()
	}

	return replace(current, next, resume)
}

func validate(current string, original os.FileInfo, path, digest string) error {
	latest, err := os.Lstat(current)
	if err != nil || !os.SameFile(original, latest) {
		return errInvalid
	}

	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxSize {
		return errInvalid
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}

	defer func() { _ = file.Close() }()

	hash := sha256.New()
	if _, err := io.Copy(hash, io.LimitReader(file, maxSize+1)); err != nil {
		return err
	}

	if hex.EncodeToString(hash.Sum(nil)) != digest {
		return errInvalid
	}

	return nil
}

func replace(current, next string, resume bool) (bool, error) {
	if err := swap(current, next); err != nil {
		return false, err
	}

	if err := launch(launcher(current), filepath.Base(filepath.Dir(next)), resume); err != nil {
		if rollback := swap(current, next); rollback != nil {
			return false, errors.Join(err, rollback, os.Rename(next, filepath.Join(filepath.Dir(next), "previous")))
		}

		return false, err
	}

	return true, nil
}
