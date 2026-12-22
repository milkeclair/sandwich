package peer

import (
	"context"
	"io"
	"regexp"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

const maxName = 253

var label = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

func validName(name string) bool {
	for part := range strings.SplitSeq(name, ".") {
		if !label.MatchString(part) {
			return false
		}
	}

	return name != ""
}

// SendName は署名を照合した端末間だけで、RDPの開始前に証明書の照合名を伝える。
func (s *Stream) SendName(ctx context.Context, name string) error {
	if s.link.recovery.Purpose != authentication.RDP {
		return ErrName
	}

	return s.sendName(ctx, name)
}

func (s *Stream) sendName(ctx context.Context, name string) error {
	length := len(name)
	if length == 0 || length > maxName {
		return ErrName
	}

	if !validName(name) {
		return ErrName
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()
	_, err := s.Write(append([]byte{byte(length)}, name...))

	if ctx.Err() != nil {
		return ctx.Err()
	}

	return err
}

// ReadName は照合名だけを消費し、後続の通信に同じStreamを使う。
func (s *Stream) ReadName(ctx context.Context) (string, error) {
	if s.link.recovery.Purpose != authentication.RDP {
		return "", ErrName
	}

	return s.receiveName(ctx)
}

func (s *Stream) receiveName(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	stop := context.AfterFunc(ctx, func() { _ = s.Close() })
	defer stop()
	name, err := readName(s)

	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	return name, err
}

func readName(src io.Reader) (string, error) {
	var size [1]byte
	if _, err := io.ReadFull(src, size[:]); err != nil {
		return "", err
	}

	if size[0] == 0 || size[0] > maxName {
		return "", ErrName
	}

	buf := make([]byte, int(size[0]))
	if _, err := io.ReadFull(src, buf); err != nil {
		return "", err
	}

	name := string(buf)
	if !validName(name) {
		return "", ErrName
	}

	return name, nil
}
