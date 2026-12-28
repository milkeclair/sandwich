//go:build cgo && (windows || linux || (darwin && !ios))

package peer

import (
	"bytes"
	"context"
	"errors"
	"image"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/media/vp9"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/pion/rtp/codecs"
)

func TestRevokedVideo(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.PhysicalSignIn, authentication.PhysicalSignIn
	first, second := host.exchange(t, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	stop := context.AfterFunc(ctx, func() {
		first.Close()
		second.Close()
	})
	defer stop()

	pair := openLoginStreams(t, links{ctx: ctx, first: first, second: second})
	var encoder vp9.Encoder
	defer encoder.Close()

	encoded := encoder.Encode(image.NewRGBA(image.Rect(0, 0, 64, 64)), 10)
	if err := pair.sender.SendLoginFrame(ctx, encoded, 100*time.Millisecond); err != nil {
		t.Fatal(err)
	}

	checkLoginFrame(t, frameCheck{ctx: ctx, receiver: pair.receiver, encoded: encoded})

	if err := host.store.Revoke(ctx, host.setup.Target); err != nil {
		t.Fatal(err)
	}

	if err := pair.sender.SendLoginFrame(ctx, encoded, 100*time.Millisecond); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("復旧を撤回した後も映像を送った", err)
	}
}

type frameCheck struct {
	ctx      context.Context
	receiver *Stream
	encoded  []byte
}

func checkLoginFrame(t *testing.T, check frameCheck) {
	t.Helper()

	ctx, receiver, encoded := check.ctx, check.receiver, check.encoded

	track, err := receiver.ConsoleLoginTrack(ctx)
	if err != nil {
		t.Fatal(err)
	}

	rtp, _, err := track.ReadRTP()
	if err != nil {
		t.Fatal(err)
	}

	var payload codecs.VP9Packet

	frame, err := payload.Unmarshal(rtp.Payload)
	if err != nil || !rtp.Marker || !bytes.Equal(frame, encoded) {
		t.Fatal("物理サインインの VP9 フレームを受信できなかった", err)
	}
}
