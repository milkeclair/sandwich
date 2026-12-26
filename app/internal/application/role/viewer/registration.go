//go:build freerdp && cgo

package viewer

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

type registration func(context.Context) error

func (check registration) guard(prompt rdp.Prompt) rdp.Prompt {
	if prompt == nil {
		return nil
	}

	return func(ctx context.Context, host string) (rdp.Account, error) {
		if err := check(ctx); err != nil {
			return rdp.Account{}, err
		}

		account, err := prompt(ctx, host)
		// 本人確認の回答は次の定期確認より早く届くことがある。
		if err == nil {
			err = check(ctx)
		}

		if err != nil {
			clear(account.Password)

			return rdp.Account{}, err
		}

		return account, nil
	}
}

func (check registration) watch(ctx context.Context, run func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	defer func() { cancel(); <-done }()

	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := check(ctx); err != nil {
					cancel()

					return
				}
			}
		}
	}()

	err := run(ctx)
	// 登録解除による切断を、通常画面への引き継ぎを許す通信終了と区別する。
	if ctx.Err() != nil {
		return ctx.Err()
	}

	// 画面の交代が次の定期確認より先に届く場合も、解除済みの登録へ戻らない。
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		if check(ctx) != nil {
			return context.Canceled
		}
	}

	return err
}
