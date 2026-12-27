package consoleagent

import (
	"context"
	"io"
	"os"

	"github.com/milkeclair/sandwich/app/internal/application/signinagent"
)

// ConsentRelay is independent of the normal-desktop input pipe but belongs to the same approved share.
type ConsentRelay interface {
	Open(context.Context, string) (io.ReadWriteCloser, error)
	Close() error
}

func verifyConsentShare(src io.Reader, share string) error {
	requested, err := signinagent.ReadConsentRequest(src)
	if err != nil {
		return err
	}
	if requested.String() != share {
		return os.ErrPermission
	}
	return nil
}
