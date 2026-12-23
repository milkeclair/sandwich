package vnc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestCancelNegotiation(t *testing.T) {
	client, server := net.Pipe()
	defer func() { _ = server.Close() }()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := Connect(ctx, Connection{Conn: client, Host: "display.test", Prompt: func(context.Context, string) (string, []byte, error) {
			t.Error("照合前に入力を要求しました")

			return "", nil, ErrLogin
		}})
		done <- err
	}()

	if err := server.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if _, err := io.WriteString(server, version); err != nil {
		t.Fatal(err)
	}

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("中断後も応答を待っています")
	}
}

func TestLoginBytes(t *testing.T) {
	var sent bytes.Buffer

	err := submit(t.Context(), &sent, Login{Host: "display.test", Prompt: func(context.Context, string) (string, []byte, error) {
		return "人", []byte("test"), nil
	}})
	if err != nil {
		t.Fatal(err)
	}

	if sent.String() != "\x00\x00\x00\x03\x00\x00\x00\x04人test" {
		t.Fatal("文字数ではなくバイト数が必要です")
	}
}

func TestCancelPrompt(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var sent bytes.Buffer

	err := submit(ctx, &sent, Login{Host: "display.test", Prompt: func(context.Context, string) (string, []byte, error) {
		cancel()

		return "tester", []byte("test"), nil
	}})
	if !errors.Is(err, context.Canceled) || sent.Len() != 0 {
		t.Fatal("中断後に認証情報を送信しました")
	}
}

func TestClearPassword(t *testing.T) {
	password := []byte("test")

	err := submit(t.Context(), io.Discard, Login{Host: "display.test", Prompt: func(context.Context, string) (string, []byte, error) {
		return "tester", password, nil
	}})
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(password, make([]byte, len(password))) {
		t.Fatal("入力したパスワードが残っています")
	}
}

func TestBlankUser(t *testing.T) {
	var sent bytes.Buffer

	err := submit(t.Context(), &sent, Login{Host: "display.test", Prompt: func(context.Context, string) (string, []byte, error) {
		return " ", []byte("test"), nil
	}})
	if !errors.Is(err, ErrLogin) || sent.Len() != 0 {
		t.Fatal("空のユーザー名で認証しました")
	}
}
