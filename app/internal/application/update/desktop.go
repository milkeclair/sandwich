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
	if !f.Enabled() || os.Getenv("SANDWICH_RESTART") == "1" {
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

	pkg := downloaded{current: current, original: original, path: path, digest: digest}

	return pkg.install(ctx, confirm)
}

type downloaded struct {
	current  string
	original os.FileInfo
	path     string
	digest   string
}

func (pkg downloaded) install(ctx context.Context, confirm func() (bool, bool)) (bool, error) {
	release, err := exclusive(pkg.current)
	if err != nil {
		return false, err
	}
	defer release()

	allow, resume := confirm()
	if !allow || ctx.Err() != nil {
		return false, ctx.Err()
	}

	if err := pkg.validate(); err != nil {
		return false, err
	}

	next, err := pkg.prepare(ctx)
	if err != nil {
		return false, err
	}

	if ctx.Err() != nil {
		return false, ctx.Err()
	}

	return replace(ctx, replacement{current: pkg.current, path: next, resume: resume})
}

func (pkg downloaded) validate() error {
	current, original, path, digest := pkg.current, pkg.original, pkg.path, pkg.digest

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

type replacement struct {
	current string
	path    string
	resume  bool
}

func replace(ctx context.Context, candidate replacement) (bool, error) {
	current, next := candidate.current, candidate.path
	if err := swap(current, next); err != nil {
		return false, err
	}

	if err := launch(ctx, restart{path: launcher(current), stage: filepath.Base(filepath.Dir(next)), resume: candidate.resume}); err != nil {
		if rollback := swap(current, next); rollback != nil {
			return false, errors.Join(err, rollback, os.Rename(next, filepath.Join(filepath.Dir(next), "previous")))
		}

		return false, err
	}

	return true, nil
}
