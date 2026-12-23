//go:build freerdp && cgo

package viewer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

func TestPicture(t *testing.T) {
	desk := NewDesktop()
	bounds := image.Rect(0, 0, 247, 123)
	desk.frames <- &rdp.Screen{RGBA: image.NewRGBA(bounds), Generation: 3}

	picture, err := desk.Next(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	raw, err := json.Marshal(picture)
	if err != nil {
		t.Fatal(err)
	}

	var reply struct {
		Image      []byte `json:"image"`
		Generation uint64 `json:"generation"`
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		t.Fatal(err)
	}

	got, err := jpeg.Decode(bytes.NewReader(reply.Image))
	if err != nil {
		t.Fatal(err)
	}

	if got.Bounds() != bounds || reply.Generation != 3 {
		t.Fatal(got.Bounds(), reply.Generation)
	}
}

func TestPictureStop(t *testing.T) {
	desk := NewDesktop()
	result := make(chan error, 1)
	go func() {
		_, err := desk.Next(t.Context())
		result <- err
	}()
	desk.finish()

	if err := <-result; !errors.Is(err, rdp.ErrStream) {
		t.Fatal(err)
	}
}

func TestPictureCanceled(t *testing.T) {
	desk := NewDesktop()
	desk.frames <- &rdp.Screen{RGBA: image.NewRGBA(image.Rect(0, 0, 10, 10)), Generation: 1}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancel()

	if _, err := desk.Next(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestPictureInvalid(t *testing.T) {
	desk := NewDesktop()
	desk.frames <- &rdp.Screen{Generation: 1}

	if _, err := desk.Next(t.Context()); !errors.Is(err, rdp.ErrStream) {
		t.Fatal(err)
	}
}
