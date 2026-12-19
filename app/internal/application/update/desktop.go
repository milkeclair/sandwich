//go:build !android

package update

import (
	"context"
	"errors"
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
	ok, err := f.Download(ctx, path)
	if !ok || err != nil {
		return false, err
	}
	// 別プロセスが先に更新した場合、古いプロセスの判定で上書きしない。
	latest, err := os.Lstat(current)
	if err != nil || !os.SameFile(original, latest) {
		return false, errInvalid
	}
	next, err := prepare(current, path)
	if err != nil {
		return false, err
	}
	allow, resume := confirm()
	if !allow || ctx.Err() != nil {
		return false, ctx.Err()
	}
	return replace(current, next, resume)
}

func replace(current, next string, resume bool) (bool, error) {
	if err := swap(current, next); err != nil {
		return false, err
	}
	if err := launch(launcher(current), resume); err != nil {
		if rollback := swap(current, next); rollback != nil {
			return false, errors.Join(err, rollback, os.Rename(next, filepath.Join(filepath.Dir(next), "previous")))
		}
		return false, err
	}
	return true, nil
}
