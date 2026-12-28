package host

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/milkeclair/sandwich/app/internal/transport/signininput"
)

type consentControl struct {
	id          string
	sent, shown uint32
	shownUntil  time.Time
}

func (control *consentControl) accept(cmd command) bool {
	if control.id == "" || cmd.ConsentID != control.id || cmd.ConsentFrame == 0 {
		return false
	}

	if cmd.Kind == "consent-shown" && cmd.ConsentFrame > control.shown && cmd.ConsentFrame <= control.sent {
		control.shown = cmd.ConsentFrame
		const shownTimeout = 4 * time.Second
		control.shownUntil = time.Now().Add(shownTimeout)

		return false
	}

	return cmd.Kind == "consent-input" && cmd.ConsentFrame == control.shown &&
		time.Now().Before(control.shownUntil) && cmd.ConsentAction.Valid()
}

func (control *consentControl) forward(ctx context.Context, local io.Writer, incoming <-chan command) error {
	for range len(incoming) {
		if err := ctx.Err(); err != nil {
			return err
		}

		cmd := <-incoming
		if !control.accept(cmd) {
			continue
		}

		writer, ok := local.(interface {
			SetWriteDeadline(time.Time) error
		})
		if !ok {
			return os.ErrInvalid
		}

		if err := writer.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
			return err
		}

		if err := signininput.Write(local, cmd.ConsentAction); err != nil {
			return err
		}
	}

	return nil
}
