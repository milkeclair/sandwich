//go:build freerdp && cgo

package viewer

import (
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

func TestRegistrationWithdrawn(t *testing.T) {
	var revoked bool
	valid := registration(func(context.Context) error {
		if revoked {
			return pairing.ErrKey
		}

		return nil
	})
	password := []byte("fixture")
	prompt := valid.guard(func(context.Context, string) (rdp.Account, error) {
		revoked = true

		return rdp.Account{Password: password}, nil
	})

	account, err := prompt(t.Context(), "pc.example")
	if !errors.Is(err, pairing.ErrKey) || account.Password != nil {
		t.Fatal("登録解除後に本人確認の回答が残っています")
	}

	if string(password) != "\x00\x00\x00\x00\x00\x00\x00" {
		t.Fatal("使わない回答が消去されていません")
	}
}

func TestRegistrationUnavailable(t *testing.T) {
	valid := registration(func(context.Context) error { return pairing.ErrKey })
	prompt := valid.guard(func(context.Context, string) (rdp.Account, error) {
		t.Fatal("登録確認前に認証画面を開きました")

		return rdp.Account{}, nil
	})

	if _, err := prompt(t.Context(), "pc.example"); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}
}

func TestWithdrawalDuringLogin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		panel := NewPanel(panelID)
		defer panel.Close()
		valid := registration(func(context.Context) error { return pairing.ErrKey })
		prompt := panel.Prompt(func(string, string) {})

		err := valid.watch(ctx, func(run context.Context) error {
			_, err := prompt(run, "pc.example")

			return err
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatal("登録解除で認証待ちが終了しません", err)
		}
	})
}

func TestWithdrawalDuringDisplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		valid := registration(func(context.Context) error { return pairing.ErrKey })

		err := valid.watch(ctx, func(run context.Context) error {
			<-run.Done()

			return io.EOF
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatal("解除による通信終了を画面の切り替えとして扱いました", err)
		}
	})
}

func TestRegistrationHandoff(t *testing.T) {
	valid := registration(func(context.Context) error { return nil })

	if err := valid.watch(t.Context(), func(context.Context) error { return io.EOF }); !errors.Is(err, io.EOF) {
		t.Fatal("通常の画面引き継ぎができません", err)
	}
}

func TestWithdrawalBeforeHandoff(t *testing.T) {
	valid := registration(func(context.Context) error { return pairing.ErrKey })

	err := valid.watch(t.Context(), func(context.Context) error { return io.ErrUnexpectedEOF })
	if !errors.Is(err, context.Canceled) {
		t.Fatal("定期確認の前に登録解除を見落としました", err)
	}
}
