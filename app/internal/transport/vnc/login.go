package vnc

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"unicode/utf8"
)

// Prompt は照合済みの名前を表示し、今回だけ使うパスワードの所有権を渡す。
type Prompt func(context.Context, string) (user string, password []byte, err error)

type Login struct {
	Host   string
	Prompt Prompt
}
type Connection struct {
	Conn net.Conn
	Login
}

// Connect は登録先に対応する証明書をOSの信頼ストアで検証する。
// 成功後は呼び出し側が画面終了時に元の接続を閉じる。
func Connect(ctx context.Context, request Connection) (*Display, error) {
	conn := request.Conn
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	display, err := login(ctx, request)
	if err != nil || ctx.Err() != nil {
		_ = conn.Close()

		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		return nil, err
	}

	return display, nil
}

func login(ctx context.Context, request Connection) (*Display, error) {
	conn := request.Conn
	if request.Host == "" || request.Prompt == nil {
		return nil, ErrSecurity
	}

	if err := negotiate(conn); err != nil {
		return nil, err
	}

	secure := tls.Client(conn, &tls.Config{ServerName: request.Host, MinVersion: tls.VersionTLS12})
	if err := secure.HandshakeContext(ctx); err != nil {
		if _, ok := errors.AsType[*tls.CertificateVerificationError](err); ok {
			return nil, ErrCertificate
		}

		return nil, ErrSecurity
	}

	if err := submit(ctx, secure, request.Login); err != nil {
		return nil, err
	}

	var result [4]byte
	if _, err := io.ReadFull(secure, result[:]); err != nil {
		return nil, err
	}

	if binary.BigEndian.Uint32(result[:]) != 0 {
		return nil, ErrLogin
	}

	return start(secure)
}

func submit(ctx context.Context, secure io.Writer, request Login) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	user, password, err := request.Prompt(ctx, request.Host)
	defer clear(password)

	if ctx.Err() != nil {
		return ctx.Err()
	}

	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}

	if err != nil {
		return ErrLogin
	}

	return writeLogin(secure, credentials{user: user, password: password})
}

type credentials struct {
	user     string
	password []byte
}

func writeLogin(secure io.Writer, login credentials) error {
	user, password := login.user, login.password
	const limit = 4096
	usernameSize, passwordSize := len(user), len(password)

	if usernameSize > limit || passwordSize > limit {
		return ErrLogin
	}

	if !valid(user, password) {
		return ErrLogin
	}

	packet := make([]byte, 8+usernameSize+passwordSize)
	defer clear(packet)
	binary.BigEndian.PutUint32(packet[:4], uint32(usernameSize))
	binary.BigEndian.PutUint32(packet[4:8], uint32(passwordSize))
	copy(packet[8:], user)
	copy(packet[8+usernameSize:], password)

	return write(secure, packet)
}

func valid(user string, password []byte) bool {
	return strings.TrimSpace(user) != "" && utf8.ValidString(user) && !strings.ContainsRune(user, 0) &&
		len(password) > 0 && utf8.Valid(password) && bytes.IndexByte(password, 0) < 0
}
