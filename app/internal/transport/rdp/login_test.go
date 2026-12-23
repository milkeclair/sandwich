//go:build freerdp && cgo

package rdp

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestSinglePrompt(t *testing.T) {
	client := newClient(t)

	login := login{ctx: t.Context(), verified: true, prompt: func(context.Context, string) (Account, error) {
		return Account{User: "example", Password: []byte("test only")}, nil
	}}
	if err := login.request(client.instance.context.settings); err != nil {
		t.Fatal(err)
	}

	if err := login.request(client.instance.context.settings); !errors.Is(err, ErrLogin) {
		t.Fatal(err)
	}
}

func TestPasswordCleared(t *testing.T) {
	client := newClient(t)
	password := []byte("試験のみ")

	login := login{ctx: t.Context(), verified: true, prompt: func(context.Context, string) (Account, error) {
		return Account{User: "example", Domain: "DESKTOP", Password: password}, nil
	}}
	if err := login.request(client.instance.context.settings); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(password, make([]byte, len(password))) {
		t.Fatal("入力が残っています")
	}
}

func TestCanceledPassword(t *testing.T) {
	client := newClient(t)
	password := []byte("test only")

	login := login{ctx: t.Context(), verified: true, prompt: func(context.Context, string) (Account, error) {
		return Account{Password: password}, context.Canceled
	}}
	if err := login.request(client.instance.context.settings); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	if !bytes.Equal(password, make([]byte, len(password))) {
		t.Fatal("取り消した入力が残っています")
	}
}

func TestInvalidAccount(t *testing.T) {
	client := newClient(t)

	login := login{ctx: t.Context(), verified: true, prompt: func(context.Context, string) (Account, error) {
		return Account{User: "example", Password: []byte("before\x00after")}, nil
	}}
	if err := login.request(client.instance.context.settings); !errors.Is(err, ErrLogin) {
		t.Fatal(err)
	}
}

func TestUnverified(t *testing.T) {
	client := newClient(t)

	login := login{ctx: t.Context(), prompt: func(context.Context, string) (Account, error) {
		t.Fatal("証明書を検証する前に認証を要求しました")

		return Account{}, context.Canceled
	}}
	if err := login.request(client.instance.context.settings); !errors.Is(err, ErrLogin) {
		t.Fatal(err)
	}
}

func TestPromptDisconnect(t *testing.T) {
	client := newClient(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	password := []byte("test only")

	login := login{ctx: ctx, verified: true, prompt: func(context.Context, string) (Account, error) {
		cancel()

		return Account{User: "example", Password: password}, nil
	}}
	if err := login.request(client.instance.context.settings); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	if login.submitted {
		t.Fatal("切断後の入力が受理されました")
	}
}
